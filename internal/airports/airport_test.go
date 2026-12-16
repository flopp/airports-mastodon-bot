package airports

import (
	"fmt"
	"math"
	"testing"
)

func makeAirportCsvData(icao, iata, lat, lon, countryCode string) []string {
	return []string{
		"1",                             // id
		icao,                            // ident
		"large",                         // type
		"Test Airport",                  // name
		lat,                             // latitude
		lon,                             // longitude
		"300",                           // elevation_ft
		"EU",                            // continent
		countryCode,                     // iso_country
		"DE-HE",                         // iso_region
		"Frankfurt",                     // city
		"yes",                           // scheduled_service
		icao,                            // icao_code
		iata,                            // iata_code
		icao,                            // gps_code
		"FRA",                           // local_code
		"https://example.com",           // website_url
		"https://wikipedia.org/Airport", // wikipedia_url
		"",                              // keywords
	}
}

func TestCreateAiportFromCsvData(t *testing.T) {
	countries := map[string]*Country{
		"DE": {Code: "DE", Name: "Germany"},
	}

	airport, err := CreateAiportFromCsvData(makeAirportCsvData("eddf", "fra", "50.5", "8.5", "DE"), countries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if airport.ICAO != "EDDF" {
		t.Errorf("ICAO = %q, want %q", airport.ICAO, "EDDF")
	}
	if airport.IATA != "FRA" {
		t.Errorf("IATA = %q, want %q", airport.IATA, "FRA")
	}
	if airport.Type != "large" {
		t.Errorf("Type = %q, want %q", airport.Type, "large")
	}
	if airport.Name != "Test Airport" {
		t.Errorf("Name = %q, want %q", airport.Name, "Test Airport")
	}
	if airport.City != "Frankfurt" {
		t.Errorf("City = %q, want %q", airport.City, "Frankfurt")
	}
	if airport.LatLon != (LatLon{50.5, 8.5}) {
		t.Errorf("LatLon = %v, want %v", airport.LatLon, LatLon{50.5, 8.5})
	}
	if !airport.HasElevation || airport.ElevationFt != 300 {
		t.Errorf("Elevation = %v (has %v), want 300 (has true)", airport.ElevationFt, airport.HasElevation)
	}
	if airport.Country != countries["DE"] {
		t.Errorf("Country = %v, want %v", airport.Country, countries["DE"])
	}
	if airport.Website != "https://example.com" {
		t.Errorf("Website = %q, want %q", airport.Website, "https://example.com")
	}
	if airport.Wikipedia != "https://wikipedia.org/Airport" {
		t.Errorf("Wikipedia = %q, want %q", airport.Wikipedia, "https://wikipedia.org/Airport")
	}
}

func TestCreateAiportFromCsvDataUsesIdentAsIcao(t *testing.T) {
	countries := map[string]*Country{"DE": {Code: "DE", Name: "Germany"}}

	// the icao_code column may differ from the ident (e.g. FAHT/FAHS); the
	// ICAO must come from the ident because runways join on the ident
	data := makeAirportCsvData("FAHT", "HDS", "50.5", "8.5", "DE")
	data[12] = "FAHS"

	airport, err := CreateAiportFromCsvData(data, countries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if airport.ICAO != "FAHT" {
		t.Errorf("ICAO = %q, want %q", airport.ICAO, "FAHT")
	}
}

func TestCreateAiportFromCsvDataClearsIataEqualToIcao(t *testing.T) {
	countries := map[string]*Country{"DE": {Code: "DE", Name: "Germany"}}

	airport, err := CreateAiportFromCsvData(makeAirportCsvData("EDDF", "EDDF", "50.5", "8.5", "DE"), countries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if airport.IATA != "" {
		t.Errorf("IATA = %q, want empty when equal to ICAO", airport.IATA)
	}
}

func TestCreateAiportFromCsvDataErrors(t *testing.T) {
	tests := []struct {
		name string
		data []string
	}{
		{"wrong length", []string{"1", "EDDF", "large"}},
		{"unknown country", makeAirportCsvData("EDDF", "FRA", "50.5", "8.5", "XX")},
		{"bad latitude", makeAirportCsvData("EDDF", "FRA", "abc", "8.5", "DE")},
		{"bad longitude", makeAirportCsvData("EDDF", "FRA", "50.5", "abc", "DE")},
		{"out of range latitude", makeAirportCsvData("EDDF", "FRA", "91", "8.5", "DE")},
		{"out of range longitude", makeAirportCsvData("EDDF", "FRA", "50.5", "181", "DE")},
	}

	countries := map[string]*Country{"DE": {Code: "DE", Name: "Germany"}}
	for _, test := range tests {
		if _, err := CreateAiportFromCsvData(test.data, countries); err == nil {
			t.Errorf("%s: expected error", test.name)
		}
	}
}

func TestCreateAiportFromCsvDataNoElevation(t *testing.T) {
	countries := map[string]*Country{"DE": {Code: "DE", Name: "Germany"}}

	data := makeAirportCsvData("EDDF", "FRA", "50.5", "8.5", "DE")
	data[6] = ""

	airport, err := CreateAiportFromCsvData(data, countries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if airport.HasElevation {
		t.Errorf("HasElevation = true, want false for empty elevation_ft")
	}
}

func TestAddRunway(t *testing.T) {
	kmPerDeg := 111.19

	tests := []struct {
		name             string
		leLatLon         LatLon
		heLatLon         LatLon
		wantRunways      int
		wantExcessiveRun int
	}{
		// both ends close to the airport
		{"close", LatLon{50, 8}, LatLon{50.1, 8}, 1, 0},
		// one end far away (0.5 degrees ~= 55 km)
		{"far he end", LatLon{50, 8}, LatLon{50.5, 8}, 0, 1},
		{"far le end", LatLon{49.5, 8}, LatLon{50, 8}, 0, 1},
		// both ends invalid
		{"invalid", LatLon{1000, 1000}, LatLon{1000, 1000}, 0, 1},
	}

	for _, test := range tests {
		airport := Airport{LatLon: LatLon{50, 8}}
		airport.AddRunway(&Runway{LeLatLon: test.leLatLon, HeLatLon: test.heLatLon})
		if len(airport.Runways) != test.wantRunways {
			t.Errorf("%s: len(Runways) = %d, want %d", test.name, len(airport.Runways), test.wantRunways)
		}
		if len(airport.ExcessiveRunways) != test.wantExcessiveRun {
			t.Errorf("%s: len(ExcessiveRunways) = %d, want %d", test.name, len(airport.ExcessiveRunways), test.wantExcessiveRun)
		}
	}

	// sanity check: 0.5 degrees of latitude is well beyond the 20 km threshold
	if 0.5*kmPerDeg <= 20.0 {
		t.Fatalf("test assumption broken: 0.5 degrees should be more than 20 km")
	}
}

func TestGetBoundingBox(t *testing.T) {
	airport := Airport{LatLon: LatLon{50, 8}}
	airport.Runways = []*Runway{
		{LeLatLon: LatLon{49.9, 7.9}, HeLatLon: LatLon{50.2, 8.2}},
		{LeLatLon: LatLon{50.1, 8.1}, HeLatLon: LatLon{50.3, 8.3}},
	}

	bb := airport.GetBoundingBox(0.01)

	expected := BoundingBox{LatLon{49.9 - 0.01, 7.9 - 0.01}, LatLon{50.3 + 0.01, 8.3 + 0.01}}
	if math.Abs(bb.Min.Lat-expected.Min.Lat) > 1e-9 || math.Abs(bb.Min.Lon-expected.Min.Lon) > 1e-9 {
		t.Errorf("Min = %v, want %v", bb.Min, expected.Min)
	}
	if math.Abs(bb.Max.Lat-expected.Max.Lat) > 1e-9 || math.Abs(bb.Max.Lon-expected.Max.Lon) > 1e-9 {
		t.Errorf("Max = %v, want %v", bb.Max, expected.Max)
	}
}

func TestGetBoundingBoxNoRunways(t *testing.T) {
	airport := Airport{LatLon: LatLon{50, 8}}

	bb := airport.GetBoundingBox(0.5)

	expected := BoundingBox{LatLon{49.5, 7.5}, LatLon{50.5, 8.5}}
	if bb != expected {
		t.Errorf("BoundingBox = %v, want %v", bb, expected)
	}
}

func TestGetBoundingBoxIgnoresInvalidRunwayEnds(t *testing.T) {
	airport := Airport{LatLon: LatLon{50, 8}}
	airport.Runways = []*Runway{
		{LeLatLon: LatLon{1000, 1000}, HeLatLon: LatLon{50.1, 8.1}},
	}

	bb := airport.GetBoundingBox(0)

	expected := BoundingBox{LatLon{50, 8}, LatLon{50.1, 8.1}}
	if bb != expected {
		t.Errorf("BoundingBox = %v, want %v", bb, expected)
	}
}

func ExampleAirport_GetBoundingBox() {
	airport := Airport{LatLon: LatLon{50, 8}}
	bb := airport.GetBoundingBox(0)
	fmt.Println(bb.Min, bb.Max)
	// Output: {50 8} {50 8}
}
