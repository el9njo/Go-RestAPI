package dashboards

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
)

func DefaultDashboardHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleDashboardGet(w, r)
	default:
		http.Error(w, "Method not supported, endpoint accepts: "+http.MethodGet+", requests only", http.StatusNotImplemented)
	}
}

func handleDashboardGet(w http.ResponseWriter, r *http.Request) {
	client := http.Client{}
	id := strings.Split(r.URL.Path, "/")[4] //retrieves id from URL

	doc, err := db.GetDocByID(id, model.REGCOLLECTION) //gets configuration for dashboard
	if err != nil {
		log.Println(err)
		//TODO: do something else
	}
	m := doc.Data()
	config := buildConfig(m)

	resp := buildDashboard(config, &client)

	w.Header().Set("content-type", "application/json")
	customjson.Encode[model.Dashboard](w, &resp)

}

func buildConfig(mp map[string]interface{}) model.Configuration {
	config := model.Configuration{
		Id:         mp["Id"].(int64),
		Country:    mp["Country"].(string),
		IsoCode:    mp["IsoCode"].(string),
		LastChange: mp["LastChange"].(time.Time),
	}

	feats := mp["Feature"].(map[string]interface{})
	config.Feature.Temperature = feats["Temperature"].(bool)
	config.Feature.Precipiation = feats["Precipiation"].(bool)
	config.Feature.Capital = feats["Capital"].(bool)
	config.Feature.Coordinates = feats["Coordinates"].(bool)
	config.Feature.Population = feats["Population"].(bool)
	config.Feature.Area = feats["Area"].(bool)

	currencies := feats["TargetCurrencies"].([]interface{})
	for _, currency := range currencies {
		config.Feature.TargetCurrencies = append(config.Feature.TargetCurrencies, currency.(string))
	}

	return config
}

func buildDashboard(config model.Configuration, client *http.Client) model.Dashboard {
	dash := model.Dashboard{
		Country:       config.Country,
		IsoCode:       config.IsoCode,
		LastRetrieval: time.Now(),
	}
	features := config.Feature
	if features.Area || features.Population || features.Capital {
		tmp := struct {
			Population int      `json:"population"`
			Area       float64  `json:"area"`
			Capital    []string `json:"capital"`
		}{}
		res, err := customhttp.Get(client, handler.COUNTRIESAPI+"alpha/"+dash.IsoCode+"?fields=population,area,capital")
		if err != nil {
			log.Println(err)
			//TODO: something else here
		}
		err = customjson.Decode[struct { // Declares what type the function should expect
			Population int      `json:"population"`
			Area       float64  `json:"area"`
			Capital    []string `json:"capital"`
		}](res.Body, &tmp)

		if features.Area { //Only way to only do one request to the API, that we could see
			dash.Feats.Area = tmp.Area
		} else if features.Population {
			dash.Feats.Population = tmp.Population
		} else {
			dash.Feats.Capital = tmp.Capital[0]
		}
		res.Body.Close()
	}

	if len(features.TargetCurrencies) > 0 {
		cur := struct {
			Mp map[string]interface{} `json:"currencies"`
		}{}
		res, err := customhttp.Get(client, handler.COUNTRIESAPI+"alpha/"+dash.IsoCode+"?fields=currencies")
		if err != nil {
			log.Println(err)
			//TODO: Handle Error
		}
		err = customjson.Decode[struct {
			Mp map[string]interface{} `json:"currencies"`
		}](res.Body, &cur)
		fmt.Println(cur)
		/*
			tmp := struct {
				Result string             `json:"result"`
				Rates  map[string]float64 `json:"rates"`
				}{}
		*/

	}

	return dash
}
