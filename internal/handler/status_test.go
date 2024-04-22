package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestStatusGet tests the GET request for the status endpoint to ensure it returns the correct status information.
func TestStatusGet(t *testing.T) {
	// Setting expected statuscodes and information for API´s and components.
	expected := model.StatusResponse{
		CountriesAPI:   200,
		MeteoAPI:       200,
		CurrencyAPI:    200,
		NotificationDB: 200,
		Webhooks:       0,
		Version:        "v1",
		Uptime:         time.Since(StartTime).Round(time.Millisecond * 10).Seconds(),
	}

	url := STATUSPATH
	ww := httptest.NewRecorder()                         // Creating a new recorder to capture HTTP responses.
	req := httptest.NewRequest(http.MethodGet, url, nil) // Creating a new HTTP GET request for the status endpoint.

	mux.ServeHTTP(ww, req)           // Using the HTTP mux to handle the test request and record the response.
	got := model.StatusResponse{}    // Initializing an empty StatusResponse to hold the actual response.
	customjson.Decode(ww.Body, &got) // Decoding the JSON response into the got structure.

	// The following are assertions checking if the expected values match the actual response values:
	if expected.CountriesAPI != got.CountriesAPI {
		t.Errorf("Expected statuscode for CountriesAPI: %v, but got: %v", expected.CountriesAPI, got.CountriesAPI)
	}
	if expected.MeteoAPI != got.MeteoAPI {
		t.Errorf("Expected statusecode for MeteoAPI: %v, but got: %v", expected.MeteoAPI, got.MeteoAPI)
	}

	if expected.CurrencyAPI != got.CurrencyAPI {
		t.Errorf("Expected statuscode for CurrencyAPI: %v, but got: %v", expected.CurrencyAPI, got.CurrencyAPI)
	}

	if expected.NotificationDB != got.NotificationDB {
		t.Errorf("Expected statuscode for NotificationDB: %v, but got: %v", expected.NotificationDB, got.NotificationDB)
	}

	if expected.Webhooks != got.Webhooks {
		t.Errorf("Not really a fail since number of webhooks changes: \n"+
			"Expected number of webhooks: %v, but got: %v", expected.Webhooks, got.Webhooks)
	}

	if expected.Version != got.Version {
		t.Errorf("Expected version: %v, but got: %v", expected.Version, got.Version)
	}

	if expected.Uptime != got.Uptime {
		t.Errorf("Expected uptime: %v, but got: %v", expected.Uptime, got.Uptime)
	}
}