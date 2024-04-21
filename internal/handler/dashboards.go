package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

func (hc *HandlerContext) DefaultDashboardHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		hc.HandleDashboardGet(w, r)
	default:
		http.Error(w, "Method not supported, endpoint accepts: "+http.MethodGet+", requests only", http.StatusNotImplemented)
	}
}

func (hc *HandlerContext) HandleDashboardGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Println("req url: ", r.URL.Path)
	if id == "" {
		http.Error(w, "Need to provide endpoint with an id", http.StatusBadRequest)
		return
	}
	doc, err := hc.DB.GetDocByID(id, model.REGCOLLECTION) //gets configuration for dashboard
	if err != nil {
		log.Println(err)
		//TODO: do something else
		return
	}
	m := doc.Data()
	config := BuildConfig(m)

	resp, err := hc.BuildDashboard(config)
	if err != nil {
		log.Println(err)
		http.Error(w, "could not build dashboard", http.StatusInternalServerError)
		return
	}

	w.Header().Set("content-type", "application/json")
	customjson.Encode[model.Dashboard](w, &resp)

	hc.TriggerRelevantWebhooks(config.IsoCode, INVOKEDASHBOARD, time.Now())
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
	config.Feature.Precipitation = feats["Precipitation"].(bool)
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

func (hc *HandlerContext) BuildDashboard(config model.Configuration) (model.Dashboard, error) {
	dash := model.Dashboard{
		Country:       config.Country,
		IsoCode:       config.IsoCode,
		LastRetrieval: time.Now(),
	}
	dash.Feats.TargetCurrencies = make(map[string]float64)

	countryRes := make([]model.CountriesAPIResponse, 1)
	oneInstance := &countryRes[0] //countries api replies with an array when searching with name
	//so in the case when we do that, oneInstance points to the single entry in the array
	features := config.Feature

	tmp, ok := hc.CountriesCache.Get(config.IsoCode)
	if !ok { //search with country name instead when isocode is omitted
		if dash.IsoCode == "" { //can do this because validation on registrations does not allow both values to be omitted
			res, err := hc.Client.Get(COUNTRIESAPI + "/name/" + dash.Country + "?fields=population,area,capital,cca2,name,currencies,latlng")
			if err != nil {
				log.Println(err)

				return model.Dashboard{}, err
			}
			err = customjson.Decode(res.Body, &countryRes)
			if err != nil {
				log.Println(err)

				return model.Dashboard{}, err
			}
			res.Body.Close()
		} else {
			res, err := hc.Client.Get(COUNTRIESAPI + "/alpha/" + dash.IsoCode + "?fields=population,area,capital,cca2,name,currencies,latlng")
			if err != nil {
				log.Println(err)

				return model.Dashboard{}, err
			}
			err = customjson.Decode(res.Body, &oneInstance)
			if err != nil {
				log.Println(err)

				return model.Dashboard{}, err
			}
			res.Body.Close()
		}

		hc.CountriesCache.Put(oneInstance.IsoCode, countryRes[0]) //caching the instance because it did not exist in the cache
		tmp = countryRes[0]
	}
	countryRes[0] = tmp.(model.CountriesAPIResponse)

	baseCur := "" //used when requesting currency
	for key := range oneInstance.Mp {
		baseCur = key
		break //only interested in what the currency is
	}

	dash.IsoCode = oneInstance.IsoCode
	dash.Country = oneInstance.Name["common"].(string)
	if features.Area { //	setting values based on what to show in the configuration
		dash.Feats.Area = oneInstance.Area
	}
	if features.Population {
		dash.Feats.Population = oneInstance.Population
	}
	if features.Capital {
		dash.Feats.Capital = oneInstance.Capital[0]
	}

	dash.Feats.Coordinates = make(map[string]float64)
	dash.Feats.Coordinates["lat"] = oneInstance.Latlng[0]
	dash.Feats.Coordinates["lon"] = oneInstance.Latlng[1]

	if len(features.TargetCurrencies) > 0 {
		tmp := struct {
			Result string             `json:"result"`
			Rates  map[string]float64 `json:"rates"`
		}{}
		res, err := hc.Client.Get(CURRENCYAPI + "/" + baseCur)
		if err != nil {
			log.Println(err)
			return model.Dashboard{}, err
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

	if features.Precipitation || features.Temperature {
		tmp := struct {
			Current map[string]interface{} `json:"current"`
		}{}
		params := "?latitude=" + strconv.Itoa(int(dash.Feats.Coordinates["lat"]))
		params += "&longitude=" + strconv.Itoa(int(dash.Feats.Coordinates["lng"]))
		params += "&current=temperature_2m,precipitation"
		res, err := hc.Client.Get(WEATHERAPI + params)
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

		if features.Precipitation {
			dash.Feats.Precipitation = tmp.Current["precipitation"].(float64)
		}
		if features.Temperature {
			dash.Feats.Temperature = tmp.Current["temperature_2m"].(float64)
		}
		res.Body.Close()
	}

	if !features.Coordinates { // returns empty but needed the coords to query temperature
		dash.Feats.Coordinates = map[string]float64{}
	}

	return dash, nil
}
