package airports

import (
	"math"
	"testing"
)

func TestLatLonIsValid(t *testing.T) {
	tests := []struct {
		latlon LatLon
		want   bool
	}{
		{LatLon{0, 0}, true},
		{LatLon{90, 180}, true},
		{LatLon{-90, -180}, true},
		{LatLon{50.5, 8.5}, true},
		{LatLon{90.1, 0}, false},
		{LatLon{-90.1, 0}, false},
		{LatLon{0, 180.1}, false},
		{LatLon{0, -180.1}, false},
		{LatLon{1000, 1000}, false},
	}

	for _, test := range tests {
		if got := test.latlon.IsValid(); got != test.want {
			t.Errorf("IsValid(%v) = %v, want %v", test.latlon, got, test.want)
		}
	}
}

func TestParseLatLon(t *testing.T) {
	tests := []struct {
		lats    string
		lons    string
		want    LatLon
		wantErr bool
	}{
		{"50.5", "8.5", LatLon{50.5, 8.5}, false},
		{"0", "0", LatLon{0, 0}, false},
		{"-90", "-180", LatLon{-90, -180}, false},
		{"90", "180", LatLon{90, 180}, false},
		{"abc", "8.5", LatLon{}, true},
		{"50.5", "xyz", LatLon{}, true},
		{"91", "8.5", LatLon{}, true},
		{"50.5", "181", LatLon{}, true},
		{"-90.5", "8.5", LatLon{}, true},
		{"50.5", "-180.5", LatLon{}, true},
		{"", "8.5", LatLon{}, true},
	}

	for _, test := range tests {
		got, err := ParseLatLon(test.lats, test.lons)
		if (err != nil) != test.wantErr {
			t.Errorf("ParseLatLon(%q, %q) error = %v, wantErr %v", test.lats, test.lons, err, test.wantErr)
			continue
		}
		if !test.wantErr && got != test.want {
			t.Errorf("ParseLatLon(%q, %q) = %v, want %v", test.lats, test.lons, got, test.want)
		}
	}
}

func TestNormalizeAngle(t *testing.T) {
	tests := []struct {
		deg  float64
		want float64
	}{
		{0, 0},
		{90, 90},
		{360, 0},
		{450, 90},
		{-90, 270},
		{-450, 270},
		{720, 0},
	}

	for _, test := range tests {
		if got := normalizeAngle(test.deg); math.Abs(got-test.want) > 1e-9 {
			t.Errorf("normalizeAngle(%v) = %v, want %v", test.deg, got, test.want)
		}
	}
}

func TestDistanceBearing(t *testing.T) {
	tests := []struct {
		from         LatLon
		to           LatLon
		wantDistance float64
		wantBearing  float64
	}{
		// 1 degree of longitude at the equator
		{LatLon{0, 0}, LatLon{0, 1}, 111.19, 90},
		// 1 degree of latitude
		{LatLon{0, 0}, LatLon{1, 0}, 111.19, 0},
		{LatLon{1, 0}, LatLon{0, 0}, 111.19, 180},
		// westward
		{LatLon{0, 1}, LatLon{0, 0}, 111.19, 270},
		// same point
		{LatLon{50, 8}, LatLon{50, 8}, 0, 0},
	}

	for _, test := range tests {
		distance, bearing, err := test.from.DistanceBearing(test.to)
		if err != nil {
			t.Errorf("DistanceBearing(%v, %v) unexpected error: %v", test.from, test.to, err)
			continue
		}
		if math.Abs(distance-test.wantDistance) > 0.01 {
			t.Errorf("DistanceBearing(%v, %v) distance = %v, want %v", test.from, test.to, distance, test.wantDistance)
		}
		if math.Abs(bearing-test.wantBearing) > 0.01 {
			t.Errorf("DistanceBearing(%v, %v) bearing = %v, want %v", test.from, test.to, bearing, test.wantBearing)
		}
	}
}

func TestDistanceBearingInvalid(t *testing.T) {
	for _, test := range []struct {
		from LatLon
		to   LatLon
	}{{LatLon{1000, 1000}, LatLon{0, 0}}, {LatLon{0, 0}, LatLon{1000, 1000}}} {
		distance, bearing, err := test.from.DistanceBearing(test.to)
		if err == nil {
			t.Errorf("DistanceBearing(%v, %v) expected error", test.from, test.to)
		}
		if distance != 0 || bearing != 0 {
			t.Errorf("DistanceBearing(%v, %v) = (%v, %v), want (0, 0) on error", test.from, test.to, distance, bearing)
		}
	}
}
