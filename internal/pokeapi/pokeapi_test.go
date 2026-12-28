package pokeapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListLocations(t *testing.T) {
	timeout := 5 * time.Second
	cacheInterval := 5 * time.Second
	t.Run("parses valid response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{
				"count": 100,
				"next": "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
				"previous": null,
				"results": [{"name": "canalave-city-area", "url": "https://pokeapi.co/api/v2/location-area/1/"}]
			}`))
		}))
		defer server.Close()

		client := NewClient(timeout, cacheInterval)
		url := server.URL
		resp, err := client.ListLocations(&url)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}

		if resp.Previous != nil {
			t.Fatalf("expected Previous to be nil, got %v", resp.Previous)
		}
		if len(resp.Results) != 1 || resp.Results[0].Name != "canalave-city-area" {
			t.Fatalf("unexpected results: %+v", resp.Results)
		}
	})

	t.Run("returns error on invalid json", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("invalid-json"))
		}))
		defer server.Close()

		client := NewClient(timeout, cacheInterval)
		url := server.URL

		if _, err := client.ListLocations(&url); err == nil {
			t.Fatalf("expected error on invalid JSON, got nil")
		}
	})
}
