package main

import (
	"fmt"
	"hafas_api/pkg/hafasapi"
	"log"
	"os"
	"strconv"
)

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func mustInt(value string) int {
	i, _ := strconv.Atoi(value)
	return i
}

func main() {
	cfg := hafasapi.Config{
		BaseURL:        getEnv("HAFAS_URL", "https://verkehrsauskunft.verbundlinie.at/hamm/gate"),
		AID:            getEnv("HAFAS_AID", "wf7mcf9bv3nv8g5f"),
		ClientID:       getEnv("HAFAS_CLIENT_ID", "VAO"),
		ClientName:     getEnv("HAFAS_CLIENT_NAME", "webapp"),
		ClientLanguage: getEnv("HAFAS_CLIENT_LANGUAGE", "vs_stv"),
		ClientVersion:  mustInt(getEnv("HAFAS_CLIENT_VERSION", "10010")),
		Language:       getEnv("HAFAS_LANGUAGE", "deu"),
	}

	client := hafasapi.NewClient(cfg)

	// Search for stops
	log.Println("Searching for stops: Graz")
	stops, err := client.SearchStops("Graz", 5)
	if err != nil {
		log.Fatalf("Error searching stops: %v", err)
	}
	fmt.Printf("Found %d stops:\n", len(stops))
	for _, stop := range stops {
		fmt.Printf("  - %s (LID: %s, ExtID: %s)\n", stop.Name, stop.Lid, stop.ExtID)
	}

	if len(stops) == 0 {
		log.Fatal("No stops found")
	}

	// Get departures for the first stop
	firstStop := stops[0]
	log.Printf("\nGetting departures for: %s (LID: %s)", firstStop.Name, firstStop.Lid)
	departures, err := client.GetDepartures(firstStop.Lid, 10)
	if err != nil {
		log.Fatalf("Error getting departures: %v", err)
	}
	fmt.Printf("Found %d departures:\n", len(departures))
	for _, dep := range departures {
		fmt.Printf("  - %s %s -> %s (Plan: %s, Real: %s, Countdown: %d min)\n",
			dep.Line, dep.Type, dep.Direction, dep.PlanTime, dep.RealTime, dep.Countdown)
	}
}
