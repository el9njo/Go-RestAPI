package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestJSONValidation(t *testing.T) {
	testConfig1 := model.Configuration{
		Country: "Norway",
		IsoCode: "NO",
		Feature: model.Feature{
			TargetCurrencies: []string{"USD", "EUR"},
		},
	}

	testConfig2 := model.Configuration{
		Country: "Norway",
		Feature: model.Feature{
			TargetCurrencies: []string{"USD"},
		},
	}

	testConfig3 := model.Configuration{
		IsoCode: "NO",
		Feature: model.Feature{
			TargetCurrencies: []string{"USD"},
		},
	}

	testConfig4 := model.Configuration{
		Feature: model.Feature{
			TargetCurrencies: []string{"USD"},
		},
	}

	testConfig5 := model.Configuration{
		Country: "Norway",
		IsoCode: "NO",
	}

	configs := []model.Configuration{testConfig1, testConfig2, testConfig3, testConfig4, testConfig5}
	expected := []bool{true, true, true, false, false}

	t.Run("JSON-VALIDATION", func(t *testing.T) {
		for i := 0; i < len(configs); i++ {
			got := ValidateJSON(configs[i])
			if got != expected[i] {
				t.Errorf("Expected: %v, but got: %v\non object: %v", expected[i], got, configs[i])
			}
		}
	})

}

func TestMergeConfigurations(t *testing.T) {
	oldConfig := map[string]interface{}{
		"Id":         int64(2),
		"Country":    "Sweden",
		"IsoCode":    "SE",
		"LastChange": time.Date(2024, time.April, 5, 15, 15, 29, 764086, time.Local),
		"Feature": map[string]interface{}{
			"Temperature":      true,
			"Precipitation":    false,
			"Capital":          true,
			"Coordinates":      true,
			"Population":       true,
			"Area":             true,
			"TargetCurrencies": []interface{}{"EUR", "NOK", "USD"},
		},
	}

	mergeConfig := map[string]interface{}{
		"country": "Norway",
		"isoCode": "NO",
		"feature": map[string]interface{}{
			"precipitation":    true,
			"targetCurrencies": []interface{}{"EUR", "USD"},
		},
	}

	expected := map[string]interface{}{
		"Id":         int64(2),
		"Country":    "Norway",
		"IsoCode":    "NO",
		"LastChange": time.Date(2024, time.April, 5, 15, 15, 29, 764086, time.Local),
		"Feature": map[string]interface{}{
			"Temperature":      true,
			"Precipitation":    true,
			"Capital":          true,
			"Coordinates":      true,
			"Population":       true,
			"Area":             true,
			"TargetCurrencies": []interface{}{"EUR", "USD"},
		},
	}

	got := mergeConfigurations(oldConfig, mergeConfig)
	if !reflect.DeepEqual(expected, got) {
		t.Errorf("got:\n%v\n, but expected:\n%v\n", got, expected)
	}

}

func TestRegistrationsGet(t *testing.T) {
	expected := []model.Configuration{
		{
			Id:      1,
			Country: "Sweden",
			IsoCode: "SE",
			Feature: model.Feature{
				Temperature:   true,
				Precipitation: false,
				Capital:       true,
				Coordinates:   true,
				Population:    true,
				Area:          true,
				TargetCurrencies: []string{
					"EUR",
					"USD",
					"NOK",
				},
			},
		},
	}
	endpoint := httptest.NewServer(http.HandlerFunc(hc.DefaultRegistrationHandler))
	ww := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, endpoint.URL, nil)

	hc.DefaultRegistrationHandler(ww, req)
	got := []model.Configuration{}
	customjson.Decode(ww.Body, &got)

	if expected[0].Id != got[0].Id {
		t.Errorf("Expected Id: %v, but got: %v", expected[0].Id, got[0].Id)
	}
	if expected[0].Country != got[0].Country {
		t.Errorf("Expected Country: %v, but got: %v", expected[0].Country, got[0].Country)
	}

	if expected[0].IsoCode != got[0].IsoCode {
		t.Errorf("Expected IsoCode: %v, but got: %v", expected[0].IsoCode, got[0].IsoCode)
	}

	if expected[0].Feature.Temperature != got[0].Feature.Temperature {
		t.Errorf("Expected Temperature: %v, but got: %v", expected[0].Feature.Temperature, got[0].Feature.Temperature)
	}

	if expected[0].Feature.Precipitation != got[0].Feature.Precipitation {
		t.Errorf("Expected Precipitation: %v, but got: %v", expected[0].Feature.Precipitation, got[0].Feature.Precipitation)
	}

	if expected[0].Feature.Capital != got[0].Feature.Capital {
		t.Errorf("Expected Capital: %v, but got: %v", expected[0].Feature.Capital, got[0].Feature.Capital)
	}

	if expected[0].Feature.Coordinates != got[0].Feature.Coordinates {
		t.Errorf("Expected Coordinates: %v, but got: %v", expected[0].Feature.Coordinates, got[0].Feature.Coordinates)
	}

	if expected[0].Feature.Population != got[0].Feature.Population {
		t.Errorf("Expected Population: %v, but got: %v", expected[0].Feature.Population, got[0].Feature.Population)
	}

	if expected[0].Feature.Area != got[0].Feature.Area {
		t.Errorf("Expected Area: %v, but got: %v", expected[0].Feature.Area, got[0].Feature.Area)
	}

	if len(expected[0].Feature.TargetCurrencies) != len(got[0].Feature.TargetCurrencies) {
		t.Errorf("Expected %d TargetCurrencies, but got: %d", len(expected[0].Feature.TargetCurrencies), len(got[0].Feature.TargetCurrencies))
	} else {
		for i := range expected[0].Feature.TargetCurrencies {
			if expected[0].Feature.TargetCurrencies[i] != got[0].Feature.TargetCurrencies[i] {
				t.Errorf("Expected TargetCurrency: %v, but got: %v", expected[0].Feature.TargetCurrencies[i], got[0].Feature.TargetCurrencies[i])
			}
		}
	}
}

func TestRegistrationsPost(t *testing.T) {
	id, _ := hc.DB.GetLastAddedId(model.REGCOLLECTION)
	id++
	expected := struct {
		Id         int64     `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}{
		Id:         id,
		LastChange: time.Now(),
	}
	config := model.Configuration{
		Country: "Sweden",
		IsoCode: "SE",
		Feature: model.Feature{
			Temperature:   true,
			Precipitation: false,
			Capital:       true,
			Coordinates:   true,
			Population:    true,
			Area:          true,
			TargetCurrencies: []string{
				"EUR",
				"USD",
				"NOK",
			},
		},
	}
	endpoint := httptest.NewServer(http.HandlerFunc(hc.DefaultRegistrationHandler))
	body, _ := json.Marshal(config)
	req, _ := http.NewRequest(http.MethodPost, endpoint.URL, bytes.NewBuffer(body))
	ww := httptest.NewRecorder()

	hc.DefaultRegistrationHandler(ww, req)
	got := struct {
		Id         int64     `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}{}
	customjson.Decode[struct {
		Id         int64     `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}](ww.Body, &got)
	
	if got.Id != expected.Id {
		t.Errorf("Expected Id: %v, but got: %v", expected.Id, got.Id)
	}
}

func TestRegistrationsPut(t *testing.T) {
	putConfig := model.Configuration{
		Country: "Norway",
		IsoCode: "NO",
		Feature: model.Feature{
			Temperature:   true,
			Precipitation: false,
			Capital:       true,
			Coordinates:   true,
			Population:    true,
			Area:          true,
			TargetCurrencies: []string{
				"EUR",
				"USD",
				"NOK",
			},
		},
	}
	endpoint := httptest.NewServer(http.HandlerFunc(hc.DefaultRegistrationHandler))
	body, _ := json.Marshal(putConfig)
	req, _ := http.NewRequest(http.MethodPut, endpoint.URL, bytes.NewBuffer(body))
	ww := httptest.NewRecorder()

	hc.DefaultRegistrationHandler(ww, req)

	if ww.Result().StatusCode != http.StatusNoContent {
		t.Errorf("Expected status code: %v, but got: %v", http.StatusNoContent, ww.Result().StatusCode)
	}
}

func TestRegistrationsDelete(t *testing.T) {
	id := "/2"
	endpoint := httptest.NewServer(http.HandlerFunc(hc.DefaultRegistrationHandler))
	req, _ := http.NewRequest(http.MethodDelete, endpoint.URL+id, nil) 
	ww := httptest.NewRecorder()

	hc.DefaultRegistrationHandler(ww, req)
	if ww.Result().StatusCode != http.StatusNoContent {
		t.Log(ww.Body.String())
		t.Errorf("Expected statuscode: %v, but got: %v", http.StatusNoContent, ww.Result().StatusCode)
	}
}
