package airports

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const countriesCsv = `id,code,name,continent,wikipedia,keywords
1,DE,Germany,EU,https://wikipedia.org/Germany,
2,FR,France,EU,https://wikipedia.org/France,
`

const airportsCsv = `id,ident,type,name,latitude_deg,longitude_deg,elevation_ft,continent,iso_country,iso_region,municipality,scheduled_service,icao_code,iata_code,gps_code,local_code,home_link,wikipedia_link,keywords
1,eddf,large_airport,Frankfurt Airport,50.0333,8.5706,364,EU,DE,DE-HE,Frankfurt,yes,EDDF,FRA,EDDF,EDDF,https://www.fra.de,https://wikipedia.org/FRA,
2,lfpg,large_airport,Paris Charles de Gaulle Airport,49.0097,2.5479,392,EU,FR,FR-IDF,Paris,yes,LFPG,CDG,LFPG,LFPG,https://www.parisaeroport.fr,https://wikipedia.org/CDG,
`

const runwaysCsv = `id,airport_ref,airport_ident,length_ft,width_ft,surface,lighted,closed,le_ident,le_latitude_deg,le_longitude_deg,le_elevation_ft,le_heading_degT,le_displaced_threshold_ft,he_ident,he_latitude_deg,he_longitude_deg,he_elevation_ft,he_heading_degT,he_displaced_threshold_ft
1,1000,eddf,13123,148,AS,1,0,07C,50.04,8.56,364,70,,25C,50.03,8.58,364,250,
2,1000,eddf,9843,197,AS,1,0,18,50.02,8.55,364,180,,36,50.05,8.59,364,360,
3,2000,lfpg,13829,197,AS,1,0,08L,49.00,2.54,392,84,,26R,49.01,2.55,392,264,
`

func writeTestFiles(t *testing.T, countries, airports, runways string) (string, string, string) {
	t.Helper()
	dir := t.TempDir()

	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write %s: %v", name, err)
		}
		return path
	}

	return write("countries.csv", countries), write("airports.csv", airports), write("runways.csv", runways)
}

func TestLoad(t *testing.T) {
	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, countriesCsv, airportsCsv, runwaysCsv)

	airports, err := Load(airportsFile, runwaysFile, countriesFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(airports) != 2 {
		t.Fatalf("len(airports) = %d, want %d", len(airports), 2)
	}

	airport := airports["EDDF"]
	if airport == nil {
		t.Fatalf("airport EDDF not found, got keys %v", keysOf(airports))
	}
	if airport.Name != "Frankfurt Airport" {
		t.Errorf("Name = %q, want %q", airport.Name, "Frankfurt Airport")
	}
	if airport.IATA != "FRA" {
		t.Errorf("IATA = %q, want %q", airport.IATA, "FRA")
	}
	if airport.Country == nil || airport.Country.Code != "DE" {
		t.Errorf("Country = %v, want DE", airport.Country)
	}
	if len(airport.Runways) != 2 {
		t.Errorf("len(Runways) = %d, want %d", len(airport.Runways), 2)
	}
	if airport.Runways[0].AirportICAO != "EDDF" {
		t.Errorf("Runway[0].AirportICAO = %q, want %q", airport.Runways[0].AirportICAO, "EDDF")
	}
	if airport.Runways[0].LeIdent != "07C" || airport.Runways[0].HeIdent != "25C" {
		t.Errorf("Runway[0] idents = %q/%q, want %q/%q", airport.Runways[0].LeIdent, airport.Runways[0].HeIdent, "07C", "25C")
	}
}

func TestLoadUnknownCountryCode(t *testing.T) {
	badAirportsCsv := strings.Replace(airportsCsv, ",DE,DE-HE,", ",XX,DE-HE,", 1)
	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, countriesCsv, badAirportsCsv, runwaysCsv)

	if _, err := Load(airportsFile, runwaysFile, countriesFile); err == nil {
		t.Error("expected error for unknown country code")
	}
}

func TestLoadDuplicateIcao(t *testing.T) {
	// duplicate the first airport row with a different name
	lines := strings.Split(strings.TrimRight(airportsCsv, "\n"), "\n")
	duplicated := strings.Join(append(lines, strings.Replace(lines[1], "Frankfurt Airport", "Duplicate Airport", 1)), "\n") + "\n"

	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, countriesCsv, duplicated, runwaysCsv)

	if _, err := Load(airportsFile, runwaysFile, countriesFile); err == nil {
		t.Error("expected error for duplicate ICAO code")
	}
}

func TestLoadUnknownRunwayAirport(t *testing.T) {
	// reference a runway to an ICAO that does not exist in the airports file
	badRunwaysCsv := strings.Replace(runwaysCsv, ",eddf,", ",zzzz,", 1)
	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, countriesCsv, airportsCsv, badRunwaysCsv)

	if _, err := Load(airportsFile, runwaysFile, countriesFile); err == nil {
		t.Error("expected error for runway with unknown airport ICAO")
	}
}

func TestLoadDuplicateCountryCode(t *testing.T) {
	lines := strings.Split(strings.TrimRight(countriesCsv, "\n"), "\n")
	// rename the France row's code to DE, creating a duplicate code
	duplicated := strings.Join(append(lines, strings.Replace(lines[2], ",FR,France,", ",DE,Francland,", 1)), "\n") + "\n"

	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, duplicated, airportsCsv, runwaysCsv)

	if _, err := Load(airportsFile, runwaysFile, countriesFile); err == nil {
		t.Error("expected error for duplicate country code")
	}
}

func TestLoadMissingFile(t *testing.T) {
	countriesFile, airportsFile, runwaysFile := writeTestFiles(t, countriesCsv, airportsCsv, runwaysCsv)

	if _, err := Load(filepath.Join(t.TempDir(), "nonexistent.csv"), runwaysFile, countriesFile); err == nil {
		t.Error("expected error for missing airports file")
	}
	if _, err := Load(airportsFile, filepath.Join(t.TempDir(), "nonexistent.csv"), countriesFile); err == nil {
		t.Error("expected error for missing runways file")
	}
	if _, err := Load(airportsFile, runwaysFile, filepath.Join(t.TempDir(), "nonexistent.csv")); err == nil {
		t.Error("expected error for missing countries file")
	}
}

func keysOf(airports map[string]*Airport) []string {
	keys := make([]string, 0, len(airports))
	for key := range airports {
		keys = append(keys, key)
	}
	return keys
}
