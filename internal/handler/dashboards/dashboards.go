package dashboards

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)
/*
type hei struct {
	hallo int
	
	http.Client
	db
}

func (h *hei) defaulthandler(w http.ResponseWriter, r *http.Request){
	h.handleget()
}

func (h *hei) init( args struct{}){
	
}
*/

func DefaultDashboardHandler(client http.Client) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request){
		switch r.Method {
		case http.MethodGet:
			HandleDashboardGet(w, r)
		default:
			http.Error(w, "Method not supported, endpoint accepts: "+http.MethodGet+", requests only", http.StatusNotImplemented)
		}
	}	
}

func HandleDashboardGet(w http.ResponseWriter, r *http.Request) {
	client := http.Client{}
	id := strings.Split(r.URL.Path, "/")[4] //retrieves id from URL

	if id == "" {
		http.Error(w, "Need to provide endpoint with an id", http.StatusBadRequest)
		return
	}
	doc, err := db.GetDocByID(id, model.REGCOLLECTION) //gets configuration for dashboard
	if err != nil {
		log.Println(err)
		//TODO: do something else
		return
	}
	m := doc.Data()
	config := BuildConfig(m)

	resp := buildDashboard(config, &client)

	w.Header().Set("content-type", "application/json")
	customjson.Encode[model.Dashboard](w, &resp)

}

func BuildConfig(mp map[string]interface{}) model.Configuration {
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

func countriesResponse() []struct {
	Population int                    `json:"population"`
	Area       float64                `json:"area"`
	Capital    []string               `json:"capital"`
	IsoCode    string                 `json:"cca2"`
	Name       map[string]interface{} `json:"name"`
} {
	return []struct {
		Population int                    `json:"population"`
		Area       float64                `json:"area"`
		Capital    []string               `json:"capital"`
		IsoCode    string                 `json:"cca2"`
		Name       map[string]interface{} `json:"name"`
	}{}
}

func buildDashboard(config model.Configuration, client *http.Client) model.Dashboard {
	dash := model.Dashboard{
		Country:       config.Country,
		IsoCode:       config.IsoCode,
		LastRetrieval: time.Now(),
	}
	dash.Feats.TargetCurrencies = make(map[string]float64)

	features := config.Feature
	if features.Area || features.Population || features.Capital {
		tmp := countriesResponse()
		res := &http.Response{}
		var err error

		//search with country name instead when isocode is omitted
		if dash.IsoCode == "" { //can do this because validation on registrations does not allow both values to be omitted
			res, err = customhttp.Get(client, handler.COUNTRIESAPI+"name/"+dash.Country+"?fields=population,area,capital,cca2,name")
		} else {
			res, err = customhttp.Get(client, handler.COUNTRIESAPI+"alpha/"+dash.IsoCode+"?fields=population,area,capital,cca2,name")
		}
		if err != nil {
			log.Println(err)
			//TODO: something else here
		}
		// TODO: refactor from 114 to 145, countries api responds with array when querying with name instead of alpha
		stupidAPI := struct {
			Population int                    `json:"population"`
			Area       float64                `json:"area"`
			Capital    []string               `json:"capital"`
			IsoCode    string                 `json:"cca2"`
			Name       map[string]interface{} `json:"name"`
		}{}

		if dash.IsoCode == "" {
			err = customjson.Decode(res.Body, &tmp)
			stupidAPI = tmp[0]
		} else {
			err = customjson.Decode(res.Body, &stupidAPI)
		}
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}

		dash.IsoCode = stupidAPI.IsoCode
		dash.Country = stupidAPI.Name["common"].(string)
		if features.Area { //Only way to only do one request to the API, that we could see
			dash.Feats.Area = stupidAPI.Area
		}
		if features.Population {
			dash.Feats.Population = stupidAPI.Population
		}
		if features.Capital {
			dash.Feats.Capital = stupidAPI.Capital[0]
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
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}
		baseCur := ""
		for key := range cur.Mp {
			baseCur = key
			break
		}

		tmp := struct {
			Result string             `json:"result"`
			Rates  map[string]float64 `json:"rates"`
		}{}
		res, err = customhttp.Get(client, handler.CURRENCYAPI+baseCur)
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}
		err = customjson.Decode[struct {
			Result string             `json:"result"`
			Rates  map[string]float64 `json:"rates"`
		}](res.Body, &tmp)
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}
		if tmp.Result != "success" {
			// TODO: Handle wrong currency:
			log.Println("FEIL CURRENCY")
		}
		//Close ur eyes, ugly code ahead.
		for key := range tmp.Rates {
			for _, val := range features.TargetCurrencies {
				if key == val {
					dash.Feats.TargetCurrencies[key] = tmp.Rates[key]
				}
			}
		}
		res.Body.Close()
	}

	coords := struct {
		Latlng []float64 `json:"latlng"`
	}{}
	res, err := customhttp.Get(client, handler.COUNTRIESAPI+"alpha/"+dash.IsoCode+"?fields=latlng")
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	err = customjson.Decode[struct {
		Latlng []float64 `json:"latlng"`
	}](res.Body, &coords)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}

	if features.Coordinates {
		dash.Feats.Coordinates = make(map[string]float64)
		dash.Feats.Coordinates["lat"] = coords.Latlng[0]
		dash.Feats.Coordinates["lon"] = coords.Latlng[1]
	}

	res.Body.Close()

	if features.Precipiation || features.Temperature {
		tmp := struct {
			Current map[string]interface{} `json:"current"`
		}{}
		params := "?latitude=" + strconv.Itoa(int(coords.Latlng[0]))
		params += "&longitude=" + strconv.Itoa(int(coords.Latlng[1]))
		params += "&current=temperature_2m,precipitation"
		res, err := customhttp.Get(client, handler.WEATHERAPI+params)
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}
		err = customjson.Decode[struct {
			Current map[string]interface{} `json:"current"`
		}](res.Body, &tmp)
		if err != nil {
			log.Println(err)
			//TODO: handle error
		}

		if features.Precipiation {
			dash.Feats.Precipiation = tmp.Current["precipitation"].(float64)
		}
		if features.Temperature {
			dash.Feats.Temperature = tmp.Current["temperature_2m"].(float64)
		}
	}

	return dash
}
