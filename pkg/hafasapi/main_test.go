package hafasapi

import (
	"testing"
	"time"
)

func TestParseTime(t *testing.T) {
	got, err := parseTime("123000", "20261228")
	if err != nil {
		t.Fatalf("parseTime returned error: %v", err)
	}

	want := time.Date(2026, 12, 28, 12, 30, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("parseTime = %v, want %v", got, want)
	}
}

func TestParseTimeWithInvalidFormat(t *testing.T) {
	_, err := parseTime("12", "2026")
	if err == nil {
		t.Fatal("parseTime should return error for invalid format")
	}
}

func TestClientSearchStops(t *testing.T) {
	// Note: This test uses the actual HAFAS API, so it may fail if:
	// - The network is not available
	// - The HAFAS API is not accessible
	// - The API response format has changed

	t.Skip("Skipping integration test - requires network access to HAFAS API")

	cfg := Config{
		BaseURL:        "https://verkehrsauskunft.verbundlinie.at/hamm/gate",
		AID:            "wf7mcf9bv3nv8g5f",
		ClientID:       "VAO",
		ClientName:     "webapp",
		ClientLanguage: "vs_stv",
		ClientVersion:  10010,
		Language:       "deu",
	}

	client := NewClient(cfg)

	stops, err := client.SearchStops("Graz", 3)
	if err != nil {
		t.Fatalf("SearchStops returned error: %v", err)
	}

	if len(stops) == 0 {
		t.Fatal("SearchStops returned no results")
	}

	if stops[0].Name == "" {
		t.Fatal("Stop name is empty")
	}
}

func TestClientGetDepartures(t *testing.T) {
	// Note: This test uses the actual HAFAS API, so it may fail if:
	// - The network is not available
	// - The HAFAS API is not accessible
	// - The API response format has changed

	t.Skip("Skipping integration test - requires network access to HAFAS API")

	cfg := Config{}
	client := NewClient(cfg) // Uses defaults

	_, err := client.GetDepartures("", 10)
	if err == nil {
		t.Fatal("GetDepartures should return error for empty lid")
	}
}
