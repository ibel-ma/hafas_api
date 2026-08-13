# HAFAS API

A Go library for accessing the HAFAS public transport service. Provides simple, direct access to stop information and departure schedules.

## Overview

The library offers:

- `SearchStops(name, limit)` — Search for stops by name
- `FindStopByLID(lid)` — Look up a specific stop by its LID (Location ID)
- `GetDepartures(lid, max)` — Get upcoming departures for a stop

## Project Structure

- `types.go` — Core types: `Config`, `Stop`, `Departure`, `Client`
- `client.go` — HAFAS client implementation with all public methods
- `main.go` — CLI example showing direct library usage
- `main_test.go` — Unit tests
- `README.md` — Documentation
- `VERIFICATION_PLAN.md` — Verification checklist
- `cmd/example/main.go` — Standalone example using the library

## How It Works

The client communicates directly with the HAFAS API (no intermediate server required). Create a client with your configuration, then call methods directly to retrieve data. Results are returned as Go structs with JSON serialization support.

Key concepts:

- **Configuration via `Config` struct** — Customize HAFAS connection parameters or use defaults
- **Direct function calls** — No network protocol overhead; zero-copy data access within the same process
- **Typed responses** — Stop and Departure data as structured Go types with JSON support
- **Error handling** — Standard Go error returns for all operations

## Prerequisites

- Go 1.20+ (or a recent Go version)

## Quick Start

### As a Library

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // Create client with default configuration
    client := NewClient(Config{})
    
    // Search for stops
    stops, err := client.SearchStops("Graz", 5)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d stops\n", len(stops))
    
    // Get departures
    if len(stops) > 0 {
        deps, err := client.GetDepartures(stops[0].Lid, 10)
        if err != nil {
            log.Fatal(err)
        }
        fmt.Printf("Found %d departures\n", len(deps))
    }
}
```

### Running Examples

Run the built-in CLI example:

```bash
go run .
```

Run the standalone example:

```bash
go run ./cmd/example
```

Run tests:

```bash
go test ./...
```

## Configuration

Default configuration is automatically applied for all empty fields. Override defaults by setting values in the `Config` struct:

```go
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
```

Or use environment variables:

```bash
export HAFAS_URL="https://..."
export HAFAS_AID="..."
export HAFAS_CLIENT_ID="VAO"
export HAFAS_CLIENT_NAME="webapp"
export HAFAS_CLIENT_LANGUAGE="vs_stv"
export HAFAS_CLIENT_VERSION="10010"
export HAFAS_LANGUAGE="deu"
go run .
```

Available configuration:

- `HAFAS_URL` — Base URL of the HAFAS endpoint
- `HAFAS_AID` — HAFAS authentication ID
- `HAFAS_CLIENT_ID` — Client ID for the HAFAS client
- `HAFAS_CLIENT_NAME` — Client name
- `HAFAS_CLIENT_LANGUAGE` — Client language / context
- `HAFAS_CLIENT_VERSION` — Client version as a number
- `HAFAS_LANGUAGE` — Language of HAFAS responses

## API Methods

### `NewClient(cfg Config) *Client`

Creates and returns a new HAFAS client. Missing config fields are populated with defaults.

### `SearchStops(name string, limit int) ([]Stop, error)`

Searches for stops matching the given name. Returns up to `limit` results (max 50). Each `Stop` contains:

- `Name` — Human-readable stop name
- `Lid` — Location ID for use with other methods
- `ExtID` — External ID

### `FindStopByLID(lid string) (*Stop, error)`

Finds a single stop by its location ID (LID).

### `GetDepartures(lid string, max int) ([]Departure, error)`

Retrieves upcoming departures for a stop. Returns up to `max` results (max 50). Each `Departure` contains:

- `Line` — Line number or name
- `Type` — Transport type (e.g., "Train", "Bus")
- `Direction` — Destination
- `PlanTime` — Scheduled departure time (HH:MM)
- `RealTime` — Actual departure time if different
- `Countdown` — Minutes until departure

## Examples

### Search and Display Stops

```bash
$ go run .
Searching for stops: Graz
Found 5 stops:
  - Graz Hauptbahnhof (LID: A=1@O=Graz Hauptbahnhof@..., ExtID: 460304000)
  - Graz Puntigam (LID: A=1@O=Graz Puntigam@..., ExtID: 460304200)
  ...
```

### Get Departures

```bash
Getting departures for: Graz Hauptbahnhof
Found 10 departures:
  - S1 Train -> Feldkirchen (Plan: 12:30, Real: 12:32, Countdown: 5 min)
  - REX Bus -> Wien (Plan: 12:45, Real: 12:45, Countdown: 20 min)
  ...
```

## Design Goals

- **No server overhead** — Use as a library; no separate process to manage
- **Direct function calls** — Simple and efficient access to HAFAS logic
- **Simple interface** — Three methods cover the common use cases
- **Testable** — `StopService` interface allows mocking for tests
- **Extensible** — Core logic isolated in `Client` type for easy customization
