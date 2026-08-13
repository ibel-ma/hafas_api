package hafasapi

import (
	"net/http"
)

type Config struct {
	BaseURL        string
	AID            string
	ClientID       string
	ClientName     string
	ClientLanguage string
	ClientVersion  int
	Language       string
}

type Stop struct {
	Name  string `json:"name"`
	Lid   string `json:"lid"`
	ExtID string `json:"ext_id"`
}

type Departure struct {
	Line      string `json:"line"`
	Type      string `json:"type"`
	Direction string `json:"direction"`
	PlanTime  string `json:"plan_time"`
	RealTime  string `json:"real_time,omitempty"`
	Countdown int    `json:"countdown"`
}

type Client struct {
	cfg        Config
	httpClient *http.Client
}

type StopService interface {
	SearchStops(name string, limit int) ([]Stop, error)
	GetDepartures(lid string, max int) ([]Departure, error)
	FindStopByLID(lid string) (*Stop, error)
}
