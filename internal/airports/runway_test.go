package airports

import "testing"

func TestCreateRunwayFromCsvData(t *testing.T) {
	data := []string{
		"1", "1000", "eddf", "12000", "150", "AS",
		"1", "0", "07", "50.0", "8.0", "300", "70", "",
		"25", "50.05", "8.1", "300", "250", "",
	}

	runway, err := CreateRunwayFromCsvData(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if runway.AirportICAO != "EDDF" {
		t.Errorf("AirportICAO = %q, want %q", runway.AirportICAO, "EDDF")
	}
	if runway.Surface != "AS" {
		t.Errorf("Surface = %q, want %q", runway.Surface, "AS")
	}
	if runway.LengthFt != 12000 {
		t.Errorf("LengthFt = %v, want %v", runway.LengthFt, 12000)
	}
	if runway.WidthFt != 150 {
		t.Errorf("WidthFt = %v, want %v", runway.WidthFt, 150)
	}
	if runway.LeLatLon != (LatLon{50.0, 8.0}) {
		t.Errorf("LeLatLon = %v, want %v", runway.LeLatLon, LatLon{50.0, 8.0})
	}
	if runway.HeLatLon != (LatLon{50.05, 8.1}) {
		t.Errorf("HeLatLon = %v, want %v", runway.HeLatLon, LatLon{50.05, 8.1})
	}
}

func TestCreateRunwayFromCsvDataMissingCoordinates(t *testing.T) {
	// empty coordinate fields must yield invalid (sentinel) latlons, not an error
	data := make([]string, 20)
	data[2] = "eddf"
	data[5] = "AS"

	runway, err := CreateRunwayFromCsvData(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if runway.LeLatLon.IsValid() {
		t.Errorf("LeLatLon = %v, want invalid", runway.LeLatLon)
	}
	if runway.HeLatLon.IsValid() {
		t.Errorf("HeLatLon = %v, want invalid", runway.HeLatLon)
	}
}

func TestCreateRunwayFromCsvDataErrors(t *testing.T) {
	tests := []struct {
		name string
		data []string
	}{
		{"wrong length", []string{"1", "2", "EDDF", "100"}},
		{"bad length value", []string{"1", "2", "EDDF", "abc", "150", "AS", "", "", "", "", "", "", "", "", "", "", "", "", "", ""}},
		{"bad width value", []string{"1", "2", "EDDF", "100", "abc", "AS", "", "", "", "", "", "", "", "", "", "", "", "", "", ""}},
		{"bad le coordinates", []string{"1", "2", "EDDF", "100", "150", "AS", "", "", "", "abc", "8.0", "", "", "", "", "50.05", "8.1", "", "", ""}},
		{"bad he coordinates", []string{"1", "2", "EDDF", "100", "150", "AS", "", "", "", "50.0", "8.0", "", "", "", "", "abc", "8.1", "", "", ""}},
	}

	for _, test := range tests {
		if _, err := CreateRunwayFromCsvData(test.data); err == nil {
			t.Errorf("%s: expected error", test.name)
		}
	}
}
