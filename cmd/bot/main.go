package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/flopp/airports-mastodon-bot/internal/airports"
	"github.com/flopp/airports-mastodon-bot/internal/bot"
	"github.com/flopp/airports-mastodon-bot/internal/data"
	sm "github.com/flopp/go-staticmaps"
	"github.com/mattn/go-mastodon"
	"golang.org/x/exp/rand"
)

const (
	usage = `USAGE: %s [OPTIONS...]
Run the airports-mastodon-bot cli. 

OPTIONS:
`
)

type Options struct {
	DataPath   string
	ConfigPath string
	DryRun     bool
}

func parseCommandLine() Options {
	data := flag.String("data", "data", "data folder")
	config := flag.String("config", "production-config.json", "json file with mastodon config")
	dryRun := flag.Bool("dry-run", false, "print the post to the terminal instead of sending it to mastodon")

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), usage, os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if len(flag.Args()) != 0 {
		fmt.Println("ERROR: invalid command line")
		flag.Usage()
		os.Exit(1)
	}

	return Options{*data, *config, *dryRun}
}

func readMastodonConfig(fileName string) (mastodon.Config, error) {
	confBytes, err := os.ReadFile(fileName)
	if err != nil {
		return mastodon.Config{}, fmt.Errorf("reading %s: %s", fileName, err)
	}

	var conf mastodon.Config
	if err = json.Unmarshal(confBytes, &conf); err != nil {
		return mastodon.Config{}, fmt.Errorf("unmarshalling %s: %s", fileName, err)
	}

	return conf, nil
}

func formatNumber(v float64) string {
	n := int64(math.Round(v))
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	digits := strconv.FormatInt(n, 10)
	var b strings.Builder
	rest := len(digits) % 3
	if rest > 0 {
		b.WriteString(digits[:rest])
	}
	for i := rest; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteString(",")
		}
		b.WriteString(digits[i : i+3])
	}
	return sign + b.String()
}

func runwayLengthFt(runway *airports.Runway) float64 {
	if runway.LengthFt > 0 {
		return runway.LengthFt
	}
	// fall back to the distance between the runway ends, like IsInteresting
	if d, _, err := runway.LeLatLon.DistanceBearing(runway.HeLatLon); err == nil {
		return d / 0.3048
	}
	return 0
}

func runwayDesignation(runway *airports.Runway) string {
	le := strings.TrimSpace(runway.LeIdent)
	he := strings.TrimSpace(runway.HeIdent)
	switch {
	case le != "" && he != "":
		return le + "/" + he
	case le != "":
		return le
	case he != "":
		return he
	default:
		return ""
	}
}

func genMessage(airport *airports.Airport) string {
	msg := ""
	if airport.City != "" {
		msg += fmt.Sprintf("%s - %s, %s\n\n", airport.Name, airport.City, airport.Country.Name)
	} else {
		msg += fmt.Sprintf("%s - %s\n\n", airport.Name, airport.Country.Name)
	}

	if airport.HasElevation {
		msg += fmt.Sprintf("Elevation: %s ft / %s m\n\n", formatNumber(airport.ElevationFt), formatNumber(airport.ElevationFt*0.3048))
	}

	type runwayWithLength struct {
		runway *airports.Runway
		length float64
	}
	runways := make([]runwayWithLength, 0, len(airport.Runways))
	for _, runway := range airport.Runways {
		if length := runwayLengthFt(runway); length > 0 {
			runways = append(runways, runwayWithLength{runway, length})
		}
	}
	sort.Slice(runways, func(i, j int) bool {
		return runways[i].length > runways[j].length
	})
	if len(runways) > 0 {
		msg += fmt.Sprintf("Runways (%d):\n", len(runways))
		for _, r := range runways {
			length := fmt.Sprintf("%s ft / %s m", formatNumber(r.length), formatNumber(r.length*0.3048))
			if designation := runwayDesignation(r.runway); designation != "" {
				msg += fmt.Sprintf("- %s: %s\n", designation, length)
			} else {
				msg += fmt.Sprintf("- %s\n", length)
			}
		}
		msg += "\n"
	}

	if airport.Wikipedia != "" {
		msg += airport.Wikipedia
		msg += "\n"
	}
	msg += fmt.Sprintf("https://www.openstreetmap.org/#map=13/%.6f/%.6f\n\n", airport.LatLon.Lat, airport.LatLon.Lon)

	tags := make([]string, 0, 4)
	if airport.ICAO != "" {
		tags = append(tags, fmt.Sprintf("#%s", airport.ICAO))
	}
	if airport.IATA != "" {
		tags = append(tags, fmt.Sprintf("#%s", airport.IATA))
	}
	if airport.City != "" {
		tags = append(tags, fmt.Sprintf("#%s", data.SanitizeName(airport.City)))
	}
	tags = append(tags, fmt.Sprintf("#%s", data.SanitizeName(airport.Country.Name)))
	tags = append(tags, "#airport", "#aviation", "#avgeeks", "#GIS")

	msg += strings.Join(tags, " ")

	return msg
}

func main() {
	options := parseCommandLine()

	mastodonConfig := mastodon.Config{}
	if !options.DryRun {
		var err error
		mastodonConfig, err = readMastodonConfig(options.ConfigPath)
		if err != nil {
			panic(fmt.Errorf("failed to read mastodon config: %w", err))
		}
	}

	airports_csv := fmt.Sprintf("%s/airports.csv", options.DataPath)
	runways_csv := fmt.Sprintf("%s/runways.csv", options.DataPath)
	countries_csv := fmt.Sprintf("%s/countries.csv", options.DataPath)

	airports_by_icao, err := airports.Load(airports_csv, runways_csv, countries_csv)
	if err != nil {
		panic(err)
	}

	interesting_airports := make([]*airports.Airport, 0)
	for _, airport := range airports_by_icao {
		if bot.IsInteresting(airport) {
			interesting_airports = append(interesting_airports, airport)
			// double insertion of large airports to raise their chance
			if airport.Type == "large_airport" {
				interesting_airports = append(interesting_airports, airport)
			}
		}
	}

	tilesOSM := sm.NewTileProviderOpenStreetMaps()
	tilesAerial := sm.NewTileProviderArcgisWorldImagery()

	s := rand.NewSource(uint64(time.Now().Unix()))
	r := rand.New(s)

	// pick a random airport for which the aerial tile provider serves real
	// imagery (and not just "Map data not yet available" placeholder tiles)
	var airport *airports.Airport
	checked := make(map[*airports.Airport]bool)
	for {
		if len(checked) >= len(interesting_airports) {
			panic("no interesting airport with aerial imagery")
		}
		airport = interesting_airports[r.Intn(len(interesting_airports))]
		if checked[airport] {
			continue
		}
		checked[airport] = true

		hasAerial, err := bot.HasAerialImagery(airport, tilesAerial)
		if err != nil {
			panic(fmt.Errorf("cannot check aerial imagery of airport '%s': %w", airport.Name, err))
		}
		if hasAerial {
			break
		}
		log.Printf("no aerial imagery for airport '%s', trying another one", airport.Name)
	}

	ctx := context.Background()

	aerialImage, err := bot.DrawAirport(airport, tilesAerial)
	if err != nil {
		panic(fmt.Errorf("cannot draw aerial image of airport '%s': %w", airport.Name, err))
	}

	osmImage, err := bot.DrawAirport(airport, tilesOSM)
	if err != nil {
		panic(fmt.Errorf("cannot draw OSM image of airport '%s': %w", airport.Name, err))
	}

	toot := &mastodon.Toot{
		Status:     genMessage(airport),
		Visibility: "public",
		Language:   "en",
	}

	if options.DryRun {
		fmt.Print(toot.Status)
		if err := os.MkdirAll(".render", 0o755); err != nil {
			panic(fmt.Errorf("cannot create .render folder: %w", err))
		}
		for fileName, image := range map[string][]byte{
			fmt.Sprintf(".render/%s-aerial.jpg", airport.ICAO): aerialImage,
			fmt.Sprintf(".render/%s-osm.jpg", airport.ICAO):    osmImage,
		} {
			if err := os.WriteFile(fileName, image, 0o644); err != nil {
				panic(fmt.Errorf("cannot write %s: %w", fileName, err))
			}
			fmt.Printf("wrote %s\n", fileName)
		}
		return
	}

	client := mastodon.NewClient(&mastodonConfig)

	if attachment, err := client.UploadMediaFromBytes(ctx, aerialImage); err == nil {
		toot.MediaIDs = append(toot.MediaIDs, attachment.ID)
	} else {
		panic(fmt.Errorf("cannot upload attachment: %w", err))
	}

	if attachment, err := client.UploadMediaFromBytes(ctx, osmImage); err == nil {
		toot.MediaIDs = append(toot.MediaIDs, attachment.ID)
	} else {
		panic(fmt.Errorf("cannot upload attachment: %w", err))
	}

	if _, err := client.PostStatus(context.Background(), toot); err != nil {
		panic(fmt.Errorf("failed to send status: %w", err))
	}
}
