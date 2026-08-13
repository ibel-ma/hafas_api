package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"hafas_api/pkg/hafasapi"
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
	// Initialize HAFAS client with config from environment or defaults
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

	// Search for stops in Graz
	fmt.Println("=== Searching for stops ===")
	stops, err := client.SearchStops("Graz", 3)
	if err != nil {
		log.Fatalf("Error searching stops: %v", err)
	}

	fmt.Printf("Found %d stops:\n", len(stops))
	for i, stop := range stops {
		fmt.Printf("%d. %s\n", i+1, stop.Name)
		fmt.Printf("   LID: %s\n", stop.Lid)
		fmt.Printf("   ExtID: %s\n\n", stop.ExtID)
	}

	if len(stops) == 0 {
		fmt.Println("No stops found")
		return
	}

	// Get departures for the first stop
	selectedStop := stops[0]
	fmt.Printf("=== Departures for %s ===\n", selectedStop.Name)

	departures, err := client.GetDepartures(selectedStop.Lid, 5)
	if err != nil {
		log.Fatalf("Error getting departures: %v", err)
	}

	fmt.Printf("Found %d departures:\n\n", len(departures))
	for i, dep := range departures {
		fmt.Printf("%d. %s %s\n", i+1, dep.Line, dep.Type)
		fmt.Printf("   Direction: %s\n", dep.Direction)
		fmt.Printf("   Plan time: %s\n", dep.PlanTime)
		if dep.RealTime != "" && dep.RealTime != dep.PlanTime {
			fmt.Printf("   Real time: %s (delayed)\n", dep.RealTime)
		}
		fmt.Printf("   Countdown: %d minutes\n\n", dep.Countdown)
	}

	// Demonstrate FindStopByLID
	fmt.Println("=== Finding stop by LID ===")
	foundStop, err := client.FindStopByLID(selectedStop.Lid)
	if err != nil {
		log.Fatalf("Error finding stop: %v", err)
	}
	fmt.Printf("Found: %s (%s)\n", foundStop.Name, foundStop.Lid)
}
