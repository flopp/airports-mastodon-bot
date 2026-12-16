package main

import (
	"strings"
	"testing"

	"github.com/flopp/airports-mastodon-bot/internal/airports"
)

func TestFormatNumber(t *testing.T) {
	tests := []struct {
		v    float64
		want string
	}{
		{0, "0"},
		{364, "364"},
		{13123.4, "13,123"},
		{-11.5, "-12"},
		{1234567, "1,234,567"},
	}

	for _, test := range tests {
		if got := formatNumber(test.v); got != test.want {
			t.Errorf("formatNumber(%v) = %q, want %q", test.v, got, test.want)
		}
	}
}

func makeAirport() *airports.Airport {
	country := &airports.Country{Code: "DE", Name: "Germany"}
	airport := &airports.Airport{
		Name: "Frankfurt Airport", ICAO: "EDDF", IATA: "FRA",
		Country: country, City: "Frankfurt",
		LatLon: airports.LatLon{Lat: 50.0333, Lon: 8.5706},
	}
	airport.AddRunway(&airports.Runway{AirportICAO: "EDDF", LengthFt: 13123, LeIdent: "07C", HeIdent: " 25C ", LeLatLon: airports.LatLon{Lat: 50.04, Lon: 8.56}, HeLatLon: airports.LatLon{Lat: 50.03, Lon: 8.58}})
	airport.AddRunway(&airports.Runway{AirportICAO: "EDDF", LengthFt: 9843, LeIdent: "18", HeIdent: "36", LeLatLon: airports.LatLon{Lat: 50.02, Lon: 8.55}, HeLatLon: airports.LatLon{Lat: 50.05, Lon: 8.59}})
	return airport
}

func TestRunwayDesignation(t *testing.T) {
	tests := []struct {
		le, he, want string
	}{
		{"07C", "25C", "07C/25C"},
		{" 18 ", "36", "18/36"},
		{"07C", "", "07C"},
		{"", "25C", "25C"},
		{"", "", ""},
	}

	for _, test := range tests {
		runway := &airports.Runway{LeIdent: test.le, HeIdent: test.he}
		if got := runwayDesignation(runway); got != test.want {
			t.Errorf("runwayDesignation(%q, %q) = %q, want %q", test.le, test.he, got, test.want)
		}
	}
}

func TestGenMessageElevationAndRunways(t *testing.T) {
	airport := makeAirport()
	airport.ElevationFt = 364
	airport.HasElevation = true

	msg := genMessage(airport)

	if !strings.Contains(msg, "Elevation: 364 ft / 111 m\n\n") {
		t.Errorf("missing elevation line in:\n%s", msg)
	}
	if !strings.Contains(msg, "Runways (2):\n") {
		t.Errorf("missing runway count in:\n%s", msg)
	}
	// longest runway first, with designations
	longest := strings.Index(msg, "- 07C/25C: 13,123 ft")
	shortest := strings.Index(msg, "- 18/36: 9,843 ft")
	if longest == -1 || shortest == -1 || longest > shortest {
		t.Errorf("runways not sorted by descending length or designations missing in:\n%s", msg)
	}
}

func TestGenMessageNoElevation(t *testing.T) {
	airport := makeAirport()

	msg := genMessage(airport)

	if strings.Contains(msg, "Elevation") {
		t.Errorf("unexpected elevation line in:\n%s", msg)
	}
	if !strings.Contains(msg, "Runways (2):\n") {
		t.Errorf("missing runway count in:\n%s", msg)
	}
}

func TestGenMessageRunwayLengthFallback(t *testing.T) {
	// no LengthFt: fall back to the distance between the runway ends
	airport := makeAirport()
	airport.Runways = []*airports.Runway{
		{AirportICAO: "EDDF", LeLatLon: airports.LatLon{Lat: 50, Lon: 8}, HeLatLon: airports.LatLon{Lat: 50.1, Lon: 8}},
	}

	msg := genMessage(airport)

	if !strings.Contains(msg, "Runways (1):\n") {
		t.Errorf("missing runway count in:\n%s", msg)
	}
	// no idents: plain length line without designation
	if strings.Contains(msg, "Runways (1):\n- :") {
		t.Errorf("unexpected empty designation in:\n%s", msg)
	}
}
