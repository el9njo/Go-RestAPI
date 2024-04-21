package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestStatusGet(t *testing.T) {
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
	ww := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)

	mux.ServeHTTP(ww, req)
	got := model.StatusResponse{}
	customjson.Decode(ww.Body, &got)

	if expected.CountriesAPI != got.CountriesAPI {
		t.Errorf("Expected statuscode: %v, but got: %v", expected.CountriesAPI, got.CountriesAPI)
	}
	if expected.MeteoAPI != got.MeteoAPI {
		t.Errorf("Expected stausecode: %v, but got: %v", expected.MeteoAPI, got.MeteoAPI)
	}

	if expected.CurrencyAPI != got.CurrencyAPI {
		t.Errorf("Expected statuscode: %v, but got: %v", expected.CurrencyAPI, got.CurrencyAPI)
	}

	if expected.NotificationDB != got.NotificationDB {
		t.Errorf("Expected statuscode: %v, but got: %v", expected.NotificationDB, got.NotificationDB)
	}

	if expected.Webhooks != got.Webhooks {
		t.Errorf("Expected webhooks: %v, but got: %v", expected.Webhooks, got.Webhooks)
	}

	if expected.Version != got.Version {
		t.Errorf("Expected version: %v, but got: %v", expected.Version, got.Version)
	}

	if expected.Uptime != got.Uptime {
		t.Errorf("Expected uptime: %v, but got: %v", expected.Uptime, got.Uptime)
	}
}
