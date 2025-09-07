package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type APIDocs struct {
	Paths map[string]map[string]interface{} `json:"paths"`
}

func FetchDocs(apiURL string) (*APIDocs, error) {
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("error fetching URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var docs APIDocs
	if err := json.NewDecoder(resp.Body).Decode(&docs); err != nil {
		return nil, fmt.Errorf("error decoding JSON: %w", err)
	}

	return &docs, nil
}
