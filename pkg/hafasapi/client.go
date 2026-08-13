package hafasapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// parseTime parses time and date strings from HAFAS API responses.
func parseTime(timeStr, dateStr string) (time.Time, error) {
	if len(timeStr) < 4 || len(dateStr) < 8 {
		return time.Time{}, fmt.Errorf("bad time format")
	}

	year, _ := strconv.Atoi(dateStr[0:4])
	month, _ := strconv.Atoi(dateStr[4:6])
	day, _ := strconv.Atoi(dateStr[6:8])
	hour, _ := strconv.Atoi(timeStr[0:2])
	minute, _ := strconv.Atoi(timeStr[2:4])

	return time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.Local), nil
}

// NewClient creates and returns a new HAFAS client with the given config.
// If optional config fields are empty, defaults are provided.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://verkehrsauskunft.verbundlinie.at/hamm/gate"
	}
	if cfg.AID == "" {
		cfg.AID = "wf7mcf9bv3nv8g5f"
	}
	if cfg.ClientID == "" {
		cfg.ClientID = "VAO"
	}
	if cfg.ClientName == "" {
		cfg.ClientName = "webapp"
	}
	if cfg.ClientLanguage == "" {
		cfg.ClientLanguage = "vs_stv"
	}
	if cfg.ClientVersion == 0 {
		cfg.ClientVersion = 10010
	}
	if cfg.Language == "" {
		cfg.Language = "deu"
	}

	return &Client{cfg: cfg, httpClient: &http.Client{Timeout: 10 * time.Second}}
}

// do sends a request to the HAFAS API and returns the parsed response.
func (c *Client) do(req any) (map[string]any, error) {
	payload := map[string]any{
		"id":        "request01",
		"ver":       "1.59",
		"lang":      c.cfg.Language,
		"auth":      map[string]any{"type": "AID", "aid": c.cfg.AID},
		"client":    map[string]any{"id": c.cfg.ClientID, "type": "WEB", "name": c.cfg.ClientName, "l": c.cfg.ClientLanguage, "v": c.cfg.ClientVersion},
		"ext":       "VAO.22",
		"formatted": false,
		"svcReqL":   []any{req},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s?rnd=%d", c.cfg.BaseURL, time.Now().UnixMilli())
	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hafas request failed: %s", resp.Status)
	}

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// SearchStops searches for stops matching the given name and returns up to limit results.
func (c *Client) SearchStops(name string, limit int) ([]Stop, error) {
	if name == "" {
		return nil, fmt.Errorf("stop name is required")
	}
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	req := map[string]any{
		"meth": "LocMatch",
		"id":   "1|1|",
		"req": map[string]any{
			"input": map[string]any{
				"loc":    map[string]any{"type": "S", "name": name},
				"maxLoc": limit,
				"field":  "S",
			},
		},
	}

	data, err := c.do(req)
	if err != nil {
		return nil, err
	}

	svcResL, ok := data["svcResL"].([]any)
	if !ok || len(svcResL) == 0 {
		return nil, fmt.Errorf("invalid API response")
	}

	svc, ok := svcResL[0].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid API response")
	}

	res, ok := svc["res"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid API response")
	}

	match, ok := res["match"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid API response")
	}

	locL, ok := match["locL"].([]any)
	if !ok {
		return nil, fmt.Errorf("invalid API response")
	}

	out := make([]Stop, 0, len(locL))
	for _, item := range locL {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		nameValue, _ := m["name"].(string)
		lid, _ := m["lid"].(string)
		extID, _ := m["extId"].(string)
		out = append(out, Stop{Name: nameValue, Lid: lid, ExtID: extID})
	}
	return out, nil
}

// FindStopByLID finds a stop by its LID.
func (c *Client) FindStopByLID(lid string) (*Stop, error) {
	if lid == "" {
		return nil, fmt.Errorf("lid is required")
	}

	stops, err := c.SearchStops(lid, 20)
	if err != nil {
		return nil, err
	}

	for _, stop := range stops {
		if stop.Lid == lid {
			return &stop, nil
		}
	}

	return nil, fmt.Errorf("stop not found")
}

// GetDepartures retrieves upcoming departures for a stop identified by its LID.
func (c *Client) GetDepartures(lid string, max int) ([]Departure, error) {
	if lid == "" {
		return nil, fmt.Errorf("lid is required")
	}
	if max <= 0 {
		max = 10
	}
	if max > 50 {
		max = 50
	}

	req := map[string]any{
		"meth": "StationBoard",
		"id":   "1|1|",
		"req": map[string]any{
			"stbLoc": map[string]any{"lid": lid},
			"type":   "DEP",
			"sort":   "PT",
			"maxJny": max,
		},
	}

	data, err := c.do(req)
	if err != nil {
		return nil, err
	}

	svcResL, ok := data["svcResL"].([]any)
	if !ok || len(svcResL) == 0 {
		return nil, fmt.Errorf("invalid response format")
	}

	res, ok := svcResL[0].(map[string]any)["res"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	journeys, ok := res["jnyL"].([]any)
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	common, ok := res["common"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	productList, ok := common["prodL"].([]any)
	if !ok {
		return nil, fmt.Errorf("invalid response format")
	}

	out := []Departure{}
	now := time.Now()

	for _, raw := range journeys {
		j, ok := raw.(map[string]any)
		if !ok {
			continue
		}

		stbStop, ok := j["stbStop"].(map[string]any)
		if !ok {
			continue
		}

		date, _ := j["date"].(string)
		dTimeS, _ := stbStop["dTimeS"].(string)

		pd, err := parseTime(dTimeS, date)
		if err != nil {
			continue
		}

		var rd time.Time
		if rawTime, ok := stbStop["dTimeR"]; ok {
			if rs, ok := rawTime.(string); ok {
				rd, err = parseTime(rs, date)
				if err != nil {
					rd = time.Time{}
				}
			}
		}

		dep := pd
		if !rd.IsZero() {
			dep = rd
		}
		if dep.Before(now) {
			continue
		}

		realTime := pd.Format("15:04")
		if !rd.IsZero() {
			realTime = rd.Format("15:04")
		}

		line := ""
		typ := ""
		if idxRaw, ok := j["prodX"].(float64); ok {
			idx := int(idxRaw)
			if idx >= 0 && idx < len(productList) {
				prod, ok := productList[idx].(map[string]any)
				if ok {
					if name, ok := prod["nameS"].(string); ok {
						line = name
					}
					if ctx, ok := prod["prodCtx"].(map[string]any); ok {
						if catOutL, ok := ctx["catOutL"].(string); ok {
							typ = catOutL
						}
					}
				}
			}
		}

		direction, _ := j["dirTxt"].(string)

		out = append(out, Departure{
			Line:      line,
			Type:      typ,
			Direction: direction,
			PlanTime:  pd.Format("15:04"),
			RealTime:  realTime,
			Countdown: int(dep.Sub(now).Minutes()),
		})
	}

	return out, nil
}
