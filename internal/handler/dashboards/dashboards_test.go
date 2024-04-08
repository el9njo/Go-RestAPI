package dashboards

import (
	"assignment-2/internal/model"
	"encoding/json"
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

var endpoint *httptest.Server
var client = http.Client{}

func TestMain(m *testing.M) {
	endpoint = httptest.NewServer(http.HandlerFunc(DefaultDashboardHandler))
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

		req, _ := http.NewRequest(http.MethodGet, tests[0].server.URL, nil)
		res, _ := client.Do(req)

		result := model.Dashboard{}
		decoder := json.NewDecoder(res.Body)

		_ = decoder.Decode(&result)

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
