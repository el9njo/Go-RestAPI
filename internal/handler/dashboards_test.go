package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/db"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	ptypes "github.com/golang/protobuf/ptypes"
	"github.com/weathersource/go-mockfs"
	pbs "google.golang.org/genproto/googleapis/firestore/v1"
	"google.golang.org/protobuf/types/known/timestamppb"

	"cloud.google.com/go/firestore/apiv1/firestorepb"
)

type Test struct {
	name       string
	server     *httptest.Server
	response   *model.Dashboard
	statusCode int
}

// var endpoint *httptest.Server
//var client = http.Client{}

var servers []*httptest.Server

var hc HandlerContext
var firestoreMock *mockfs.MockServer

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
		jsonData := `{"name":{"common":"Sweden","official":"Kingdom of Sweden","nativeName":{"swe":{"official":"Konungariket Sverige","common":"Sverige"}}},"cca2":"SE","capital":["Stockholm"],"area":450295.0,"population":10353442}`
		fmt.Fprint(w, jsonData)
	}))

	COUNTRIESAPI = CountriesMock.URL
	CountriesMock.URL = CountriesMock.URL + "alpha/SE/?fields=population,area,capital,cca2,name,currencies,latlng"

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

	dbCTX, firestoreMock, err := db.Init(true)
	if err != nil {
		log.Fatal("Could not create mock services... try again")
		return
	}

	// Populate a mock document "b" in collection "C"
	var (
		aTime = time.Date(2017, 1, 26, 0, 0, 0, 0, time.UTC)
		//aTime2         = time.Date(2017, 2, 5, 0, 0, 0, 0, time.UTC)
		aTimestamp, _ = ptypes.TimestampProto(aTime)
		//aTimestamp2, _ = ptypes.TimestampProto(aTime2)
		dbPath = "projects/projectID/databases/(default)"
		path   = "projects/projectID/databases/(default)/documents/registrations/2"
		strArr = []*firestorepb.Value{
			{ValueType: &firestorepb.Value_StringValue{"USD"}},
			{ValueType: &firestorepb.Value_StringValue{"EUR"}},
			{ValueType: &firestorepb.Value_StringValue{"NOK"}},
		}
		pdoc = &pbs.Document{
			Name:       path,
			CreateTime: aTimestamp,
			UpdateTime: aTimestamp,
			Fields: map[string]*firestorepb.Value{
				"Id":      {ValueType: &firestorepb.Value_IntegerValue{int64(2)}},
				"Country": {ValueType: &firestorepb.Value_StringValue{"Sweden"}},
				"IsoCode": {ValueType: &firestorepb.Value_StringValue{"SE"}},
				"Feature": {ValueType: &firestorepb.Value_MapValue{
					MapValue: &firestorepb.MapValue{
						Fields: map[string]*firestorepb.Value{
							"Area":         {ValueType: &firestorepb.Value_BooleanValue{true}},
							"Capital":      {ValueType: &firestorepb.Value_BooleanValue{true}},
							"Coordinates":  {ValueType: &firestorepb.Value_BooleanValue{true}},
							"Population":   {ValueType: &firestorepb.Value_BooleanValue{true}},
							"Precipiation": {ValueType: &firestorepb.Value_BooleanValue{true}},
							"TargetCurrencies": {ValueType: &firestorepb.Value_ArrayValue{
								ArrayValue: &firestorepb.ArrayValue{
									Values: strArr,
								},
							}},
						},
					},
				}},
				"LastChange": {ValueType: &firestorepb.Value_TimestampValue{
					TimestampValue: timestamppb.Now(),
				}},
			},
		}
	)
	firestoreMock.AddRPC(&firestorepb.BatchGetDocumentsRequest{
		Database:  dbPath,
		Documents: []string{path},
	}, &firestorepb.BatchGetDocumentsResponse{
		Result: &firestorepb.BatchGetDocumentsResponse_Found{pdoc},
	})

	hc = NewHandlerContext(dbCTX, true)

	m.Run()
}

func TestDefaultDashboardHandler(t *testing.T) {
	test := Test{
		name:   "basic-with-existing-config",
		server: httptest.NewServer(http.HandlerFunc(hc.DefaultDashboardHandler)),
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
	}

	t.Run(test.name, func(t *testing.T) {
		defer test.server.Close()

		req, _ := http.NewRequest(http.MethodGet, test.server.URL+"/2", nil)
		//res, _ := hc.Client.Do(req)
		
		rr := httptest.NewRecorder()
		hc.DefaultDashboardHandler(rr, req)

		fmt.Println(rr.Body.String())
		/*
			dash := model.Dashboard{}
			decoder := json.NewDecoder(rr.Body)

			_ = decoder.Decode(&dash)
		*/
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
