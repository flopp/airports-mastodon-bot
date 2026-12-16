package airports

import "testing"

func TestCreateCountryFromCsvData(t *testing.T) {
	country, err := CreateCountryFromCsvData([]string{"1", "DE", "Germany", "EU", "https://wikipedia.org/Germany", "deutschland"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if country.Code != "DE" {
		t.Errorf("Code = %q, want %q", country.Code, "DE")
	}
	if country.Name != "Germany" {
		t.Errorf("Name = %q, want %q", country.Name, "Germany")
	}
}

func TestCreateCountryFromCsvDataWrongLength(t *testing.T) {
	for _, data := range [][]string{nil, {"1", "DE", "Germany", "EU"}} {
		if _, err := CreateCountryFromCsvData(data); err == nil {
			t.Errorf("CreateCountryFromCsvData(%v) expected error", data)
		}
	}
}
