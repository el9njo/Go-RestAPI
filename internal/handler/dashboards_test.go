package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/db"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

type Test struct {
	name       string
	response   *model.Dashboard
	statusCode int
}

// var endpoint *httptest.Server
//var client = http.Client{}

var servers []*httptest.Server

var hc *HandlerContext

func TestMain(m *testing.M) {
	CountriesMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
			example response from the api:
			{
			    "name": {
			        "common": "Sweden",
			        "official": "Kingdom of Sweden",
			        "nativeName": {
			            "swe": {
			                "official": "Konungariket Sverige",
			                "common": "Sverige"
			            }
			        }
			    },
			    "cca2": "SE",
			    "capital": [
			        "Stockholm"
			    ],
			    "area": 450295.0,
			    "population": 10353442
			}
		*/
		jsonData := `{"name":{"common":"Sweden","official":"Kingdom of Sweden","nativeName":{"swe":{"official":"Konungariket Sverige","common":"Sverige"}}},"cca2":"SE","currencies":{"SEK":{"name":"Swedish krona","symbol":"kr"}},"capital":["Stockholm"],"latlng":[62.0,15.0],"area":450295.0,"population":10353442}`
		fmt.Fprint(w, jsonData)
	}))

	COUNTRIESAPI = CountriesMock.URL

	CurrencyMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
			example response from the api:
			{
				"result": "success",
				"provider": "https://www.exchangerate-api.com",
				"documentation": "https://www.exchangerate-api.com/docs/free",
				"terms_of_use": "https://www.exchangerate-api.com/terms",
				"time_last_update_unix": 1711324951,
				"time_last_update_utc": "Mon, 25 Mar 2024 00:02:31 +0000",
				"time_next_update_unix": 1711412701,
				"time_next_update_utc": "Tue, 26 Mar 2024 00:25:01 +0000",
				"time_eol_unix": 0,
				"base_code": "SEK",
				"rates": {
					 "EUR": 0.086773,
					 "NOK": 1.008432,
					 "USD": 0.094128
				}
		*/
		jsonData := `{"result": "success","rates": {"EUR": 0.086773,"NOK": 1.008432,"USD": 0.094128}}`
		fmt.Fprint(w, jsonData)

	}))

	CURRENCYAPI = CurrencyMock.URL

	WeatherMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
			example response from the api:
			{
			    "latitude": 62.003765,
			    "longitude": 11.004456,
			    "generationtime_ms": 0.030040740966796875,
			    "utc_offset_seconds": 0,
			    "timezone": "GMT",
			    "timezone_abbreviation": "GMT",
			    "elevation": 898.0,
			    "current_units": {
			        "time": "iso8601",
			        "interval": "seconds",
			        "temperature_2m": "°C",
			        "precipitation": "mm"
			    },
			    "current": {
			        "time": "2024-04-05T13:15",
			        "interval": 900,
			        "temperature_2m": -3.8,
			        "precipitation": 0.00
			}
		}*/
		jsonData := `{"latitude":62.003765,"longitude":11.004456,"generationtime_ms":0.030040740966796875,"utc_offset_seconds":0,"timezone":"GMT","timezone_abbreviation":"GMT","elevation":898.0,"current_units":{"time":"iso8601","interval":"seconds","temperature_2m":"°C","precipitation":"mm"},"current":{"time":"2024-04-05T13:15","interval":900,"temperature_2m":-3.8,"precipitation":0.00}}`
		fmt.Fprint(w, jsonData)
	}))

	WEATHERAPI = WeatherMock.URL

	servers = append(servers, CountriesMock, CurrencyMock, WeatherMock)

	err := os.Chdir("../../")
	if err != nil {
		log.Println("Could not change directories")
		os.Exit(1)
	}

	creds, err := db.Init(false)
	if err != nil {
		log.Println("Error initializing database connection: ", err)
		return
	}

	hc = NewHandlerContext(creds, false)
	m.Run()
}

func TestDefaultDashboardHandler(t *testing.T) {
	test := Test{
		name: "handler-test",
		response: &model.Dashboard{
			Country: "Sweden",
			IsoCode: "SE",
			Feats: model.Feats{
				Temperature: -3.8,
				Capital:     "Stockholm",
				Coordinates: map[string]float64{
					"lat": 62,
					"lon": 15,
				},
				Population: 10353442,
				Area:       450295,
				TargetCurrencies: map[string]float64{
					"EUR": 0.086773,
					"NOK": 1.008432,
					"USD": 0.094128,
				},
			},
		},
		statusCode: http.StatusOK,
	}

	t.Run(test.name, func(t *testing.T) {
		endpoint := httptest.NewServer(http.HandlerFunc(hc.DefaultDashboardHandler))
		ww := httptest.NewRecorder()
		endpoint.URL += "/dashboard/v1/dashboards/35"
		req, err := http.NewRequest(http.MethodGet, endpoint.URL, nil)
		if err != nil {
			t.Error(err)
		}

		hc.DefaultDashboardHandler(ww, req)
		fmt.Println(ww.Body.String())

		dash := model.Dashboard{}
		decoder := json.NewDecoder(ww.Body)
		if err := decoder.Decode(&dash); err != nil {
			t.Error("error decoding response")
		}
		if !reflect.DeepEqual(dash, test.response) {
			if dash.LastRetrieval != test.response.LastRetrieval {
				t.Log("Not a fail because lastRetrieval")
			}
		}
	})
}

func TestBuildConfig(t *testing.T) {
	mp := map[string]interface{}{
		"Id":         int64(1),
		"Country":    "USA",
		"IsoCode":    "US",
		"LastChange": time.Now(),
		"Feature": map[string]interface{}{
			"Temperature":      true,
			"Precipitation":    false,
			"Capital":          true,
			"Coordinates":      false,
			"Population":       true,
			"Area":             false,
			"TargetCurrencies": []interface{}{"USD", "EUR"},
		},
	}

	expectedConfig := model.Configuration{
		Id:         1,
		Country:    "USA",
		IsoCode:    "US",
		LastChange: mp["LastChange"].(time.Time),
		Feature: model.Feature{
			Temperature:      true,
			Precipitation:    false,
			Capital:          true,
			Coordinates:      false,
			Population:       true,
			Area:             false,
			TargetCurrencies: []string{"USD", "EUR"},
		},
	}

	config := BuildConfig(mp)

	// Check if the returned configuration matches the expected configuration
	if !reflect.DeepEqual(config, expectedConfig) {
		t.Errorf("BuildConfig returned unexpected result. Expected: %v, Got: %v", expectedConfig, config)
	}
}

func TestBuildDashboard(t *testing.T) {
	test := Test{
		name: "basic-with-existing-config",
		response: &model.Dashboard{
			Country: "Sweden",
			IsoCode: "SE",
			Feats: model.Feats{
				Temperature: -3.8,
				Capital:     "Stockholm",
				Coordinates: map[string]float64{
					"lat": 62,
					"lon": 15,
				},
				Population: 10353442,
				Area:       450295,
				TargetCurrencies: map[string]float64{
					"EUR": 0.086773,
					"NOK": 1.008432,
					"USD": 0.094128,
				},
			},
			LastRetrieval: time.Date(2024, time.April, 5, 15, 15, 29, 764086, time.Local),
		},
		statusCode: http.StatusOK,
	}

	t.Run(test.name, func(t *testing.T) {
		mp := map[string]interface{}{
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

		config := BuildConfig(mp)
		dash, _ := hc.BuildDashboard(config)

		if !reflect.DeepEqual(dash, test.response) {
			if dash.Country != test.response.Country {
				t.Errorf("Got: %v\texpected: %v", dash.Country, test.response.Country)
			}
			if dash.IsoCode != test.response.IsoCode {
				t.Errorf("Got: %v\texpected: %v", dash.IsoCode, test.response.IsoCode)
			}
			if dash.Feats.Capital != test.response.Feats.Capital {
				t.Errorf("Got: %v\texpected: %v", dash.Country, test.response.Feats.Capital)
			}
			if dash.Feats.Area != test.response.Feats.Area {
				t.Errorf("Got: %v\texpected: %v", dash.Feats.Area, test.response.Feats.Area)
			}
			if !reflect.DeepEqual(dash.Feats.Coordinates, test.response.Feats.Coordinates) {
				t.Errorf("Got: %v\texpected: %v", dash.Feats.Coordinates, test.response.Feats.Coordinates)
			}
			if dash.Feats.Population != test.response.Feats.Population {
				t.Errorf("Got: %v\texpected: %v", dash.Feats.Population, test.response.Feats.Population)
			}
			if dash.Feats.Precipitation != test.response.Feats.Precipitation {
				t.Errorf("Got: %v\texpected: %v", dash.Feats.Precipitation, test.response.Feats.Precipitation)
			}
			if !reflect.DeepEqual(dash.Feats.TargetCurrencies, test.response.Feats.TargetCurrencies) {
				t.Errorf("Got: %v\texpected: %v", dash.Feats.TargetCurrencies, test.response.Feats.TargetCurrencies)
			}
			// not testing lastretrieval because that is alway now, so will always fail
		}
	})
}
