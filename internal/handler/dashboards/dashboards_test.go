package dashboards

import (
	"assignment-2/internal/model"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

type Test struct {
	name       string
	server     *httptest.Server
	response   *model.Dashboard
	statusCode int
}

/*
var heitest interface {
	db Mock.mockhei

}
*/

//var endpoint *httptest.Server
var client = http.Client{}

var servers []*httptest.Server

func TestMain(m *testing.M) {
	CountriesMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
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
	}))

	CountriesMock.URL = "http://129.241.150.113:8080/v3.1/alpha/se?fields=name,population,area,capital,cca2"

	CurrencyMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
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
	}))

	CurrencyMock.URL = "http://129.241.150.113:9090/currency/SEK"

	WeatherMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		/*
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
	}))

	WeatherMock.URL = "https://api.open-meteo.com/v1/forecast?latitude=62&longitude=11&current=temperature_2m,precipitation"

	servers = append(servers, CountriesMock, CurrencyMock, WeatherMock)

	m.Run()
}

func TestDefaultDashboardHandler(t *testing.T) {
	tests := []Test{
		{
			name:   "basic-with-existing-config",
			server: httptest.NewServer(http.HandlerFunc(DefaultDashboardHandler)),
			response: &model.Dashboard{
				Country: "Sweden",
				IsoCode: "SE",
				Feats: model.Feats{
					Temperature: -2.3,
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
		},
	}

	t.Run(tests[0].name, func(t *testing.T) {
		defer tests[0].server.Close()

		req, _ := http.NewRequest(http.MethodGet, servers[0].URL, nil)
		res, _ := client.Do(req)

		var data interface{}
		decoder := json.NewDecoder(res.Body)

		_ = decoder.Decode(&data)

		fmt.Println(data)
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
			"Precipiation":     false,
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
		Feature: model.Features{
			Temperature:      true,
			Precipiation:     false,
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

/*
{
    "country": "Sweden",
    "isoCode": "SE",
    "features": {
        "temperature": -2.3,
        "capital": "Stockholm",
        "coordinates": {
            "lat": 62,
            "lon": 15
        },
        "population": 10353442,
        "area": 450295,
        "targetCurrencies": {
            "EUR": 0.086773,
            "NOK": 1.008432,
            "USD": 0.094128
        }
    },
    "lastRetrieval": "2024-04-05T15:15:29.764086+02:00"
}
*/
