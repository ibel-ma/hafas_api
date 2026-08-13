# Verification Plan

## Goal
Ensure the HAFAS API project builds cleanly, responds correctly at runtime, and can be extended safely for Verkehrsverbund Steiermark integration.

## Verification Checklist

### 1. Build verification
- Run `go test ./...`
- Run `go build ./...`
- Confirm the project exits successfully with no compiler errors

### 2. Runtime verification
- Start the server with `go run .`
- Verify `/health` returns HTTP 200 and JSON status `ok`
- Verify `/stops?name=Graz` returns a valid JSON response structure
- Verify `/departures?lid=...` returns a valid JSON response structure when a valid LID is supplied

### 3. Error handling verification
- Confirm missing `name` on `/stops` returns HTTP 400
- Confirm missing `lid` on `/departures` returns HTTP 400
- Confirm invalid or unreachable HAFAS upstream returns a controlled error response

### 4. Integration readiness verification
- Confirm configuration can be overridden via environment variables
- Confirm the implementation can be adapted to a different HAFAS endpoint or credentials without code changes to the router layer
- Confirm parser logic remains testable through unit tests

## Suggested test commands

```bash
cd /Users/martinibel/PYTHON/hafas_api
go test ./...
go build ./...
go run .
```

## Expected outcome
The project should build successfully, the local server should start, and the API endpoints should return predictable JSON responses for valid and invalid input.
