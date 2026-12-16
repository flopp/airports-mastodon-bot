package main

import (
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/flopp/airports-mastodon-bot/internal/airports"
	"github.com/flopp/airports-mastodon-bot/internal/bot"
)

const (
	usage = `USAGE: %s [OPTIONS...]
Print statistics about the airport data.

OPTIONS:
`
)

type Options struct {
	DataPath string
}

func parseCommandLine() Options {
	data := flag.String("data", "data", "data folder")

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

	return Options{*data}
}

func main() {
	options := parseCommandLine()

	airports_csv := fmt.Sprintf("%s/airports.csv", options.DataPath)
	runways_csv := fmt.Sprintf("%s/runways.csv", options.DataPath)
	countries_csv := fmt.Sprintf("%s/countries.csv", options.DataPath)

	airports_by_icao, err := airports.Load(airports_csv, runways_csv, countries_csv)
	if err != nil {
		panic(err)
	}

	fmt.Printf("airports: %d\n", len(airports_by_icao))

	types := make(map[string]int)
	for _, airport := range airports_by_icao {
		types[airport.Type]++
	}
	type_names := make([]string, 0, len(types))
	for t := range types {
		type_names = append(type_names, t)
	}
	sort.Strings(type_names)
	for _, t := range type_names {
		fmt.Printf("  %-16s %6d\n", t, types[t])
	}

	runways := 0
	excessive_runways := 0
	interesting := 0
	interesting_types := make(map[string]int)
	// size of the pool that cmd/bot picks a random airport from: interesting
	// airports, with large airports inserted twice to raise their chance
	pool := 0
	countries := make(map[string]int)
	min_lat := 90.0
	max_lat := -90.0
	for _, airport := range airports_by_icao {
		runways += len(airport.Runways)
		excessive_runways += len(airport.ExcessiveRunways)

		if !bot.IsInteresting(airport) {
			continue
		}

		interesting++
		interesting_types[airport.Type]++
		pool++
		if airport.Type == "large_airport" {
			pool++
		}
		countries[airport.Country.Name]++

		if airport.LatLon.Lat < min_lat {
			min_lat = airport.LatLon.Lat
		}
		if airport.LatLon.Lat > max_lat {
			max_lat = airport.LatLon.Lat
		}
	}

	fmt.Printf("\nrunways: %d (%d excessive)\n", runways, excessive_runways)

	fmt.Printf("\ninteresting airports: %d (selection pool: %d)\n", interesting, pool)
	interesting_type_names := make([]string, 0, len(interesting_types))
	for t := range interesting_types {
		interesting_type_names = append(interesting_type_names, t)
	}
	sort.Strings(interesting_type_names)
	for _, t := range interesting_type_names {
		fmt.Printf("  %-16s %6d\n", t, interesting_types[t])
	}
	fmt.Printf("  latitude range: %.2f .. %.2f\n", min_lat, max_lat)

	country_names := make([]string, 0, len(countries))
	for c := range countries {
		country_names = append(country_names, c)
	}
	sort.Slice(country_names, func(i, j int) bool {
		return countries[country_names[i]] > countries[country_names[j]]
	})
	fmt.Println("\ntop countries:")
	for i, c := range country_names {
		if i >= 10 {
			break
		}
		fmt.Printf("  %-30s %6d\n", c, countries[c])
	}
}
