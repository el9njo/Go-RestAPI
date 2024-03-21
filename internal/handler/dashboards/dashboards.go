package dashboards

import (
	"assignment-2/internal/model"
	"fmt"
	//"assignment-2/internal/handler"
	//"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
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
	config := model.Configuration{
		Id:         m["Id"].(int64),
		Country:    m["Country"].(string),
		IsoCode:    m["IsoCode"].(string),
		Feature:    m["Feature"].(map[string]interface{}),
		LastChange: m["LastChange"].(time.Time),
	}
	resp := buildDashboard(config, &client)

	w.Header().Set("content-type", "application/json")
	customjson.Encode[model.Dashboard](w, &resp)
}

func buildDashboard(config model.Configuration, client *http.Client) model.Dashboard {
	dash := model.Dashboard{
		Country:       config.Country,
		IsoCode:       config.IsoCode,
		LastRetrieval: time.Now(),
	}
	features := model.Features{
		Temperature: config.Feature["Temperature"].(bool),
		Precipiation: config.Feature["Precipiation"].(bool),
		Capital: config.Feature["Capital"].(bool),
		Coordinates: config.Feature["Coordinates"].(bool),
		Population: config.Feature["Population"].(bool),
		Area: config.Feature["Area"].(bool),
		TargetCurrencies: config.Feature["TargetCurrencies"].([]string),
	}
	fmt.Println(features)
	/*
		if features.Area {
			res, err := customhttp.Get(client, handler.COUNTRIESAPI+"/alpha/"+dash.IsoCode+"?fields=population")
			if err != nil {
				log.Println(err)
				dash.Feats.Area = 0.0
			}
			err = customjson.Decode[float64](res.Body, &dash.Feats.Area)
			if err != nil {
				log.Println(err)
				dash.Feats.Area = 0.0
			}
		}
	*/

	return dash
}
