package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
<<<<<<< internal/handler/registrations.go
	"log"
	"net/http"
	"strings"
	"time"
)

func (hc *HandlerContext) DefaultRegistrationHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		hc.handleRegistrationsGet(w, r)
	case http.MethodPost:
		hc.handlePost(w, r)
	case http.MethodPut:
		hc.handlePut(w, r)
	case http.MethodPatch:
		hc.handlePatch(w, r)
	case http.MethodDelete:
		hc.handleDelete(w, r)
>>>>>>> internal/handler/registrations.go
	default:
		{
			output := "Method not allowed, use one of the following methods:\n"
			output += http.MethodGet + ", " + http.MethodPost + ", " + http.MethodPut + ", " + http.MethodPatch + ", " + http.MethodDelete
			http.Error(w, output, http.StatusNotImplemented)
		}
	}
}

<<<<<<< internal/handler/registrations.go
func (hc *HandlerContext) handleRegistrationsGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.Header().Set("content-type", "application/json")
	if id != "" {
		doc, err := hc.DB.GetDocByID(id, model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
		if err != nil {
			log.Println(err)
			//TODO: handle error
			return
		}

		m := doc.Data()
		config := BuildConfig(m)
		customjson.Encode(w, &config)
		return
	}
<<<<<<< internal/handler/registrations.go
	docs, err := hc.DB.GetAllInCollection(model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}
	configs := make([]model.Configuration, 0)
	for _, doc := range docs {
		config := BuildConfig(doc.Data())
		configs = append(configs, config)
	}
	customjson.Encode[[]model.Configuration](w, &configs)
}

<<<<<<< internal/handler/registrations.go
func (hc *HandlerContext) handlePost(w http.ResponseWriter, r *http.Request) {
>>>>>>> internal/handler/registrations.go
	config := model.Configuration{}

	err := customjson.Decode(r.Body, &config)
	if err != nil {
		log.Println(err)
	}
	config.LastChange = time.Now()
<<<<<<< internal/handler/registrations.go
>>>>>>> internal/handler/registrations.go
	if !ValidateJSON(config) {
		log.Println("could not validate json object")
		return
	}

<<<<<<< internal/handler/registrations.go
	id, err := hc.DB.GetLastAddedId(model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go

	if err != nil {
		log.Println(err)
		return
	}

	id++
	config.Id = id
<<<<<<< internal/handler/registrations.go
	_, err = hc.DB.AddDocument(config, model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
	if err != nil {
		log.Println(err)
		return
	}
<<<<<<< internal/handler/registrations.go
	hc.TriggerRelevantWebhooks(config.IsoCode, REGISTERCONFIG)
>>>>>>> internal/handler/registrations.go
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	tmp := struct {
		Id         int64     `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}{
		Id:         config.Id,
		LastChange: config.LastChange,
	}
	customjson.Encode[struct {
		Id         int64     `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}](w, &tmp)
}

<<<<<<< internal/handler/registrations.go
func (hc *HandlerContext) handlePut(w http.ResponseWriter, r *http.Request) {
>>>>>>> internal/handler/registrations.go
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "provide an id for the endpoint, or use "+http.MethodPost+" to add new config", http.StatusBadRequest)
		return
	}
<<<<<<< internal/handler/registrations.go
>>>>>>> internal/handler/registrations.go
	newConfig := model.Configuration{}
	err := customjson.Decode(r.Body, &newConfig)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
<<<<<<< internal/handler/registrations.go
	doc, err := hc.DB.GetDocByID(id, model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	m := doc.Data()
	newConfig.Id = m["Id"].(int64)
	newConfig.LastChange = time.Now()

<<<<<<< internal/handler/registrations.go
	hc.TriggerRelevantWebhooks(m["IsoCode"].(string), CHANGECONFIG)
>>>>>>> internal/handler/registrations.go

	if !ValidateJSON(newConfig) {
		log.Println("Could not validate configuration")
	}

<<<<<<< internal/handler/registrations.go
	if err := hc.DB.OverWriteDocument(doc.Ref, newConfig); err != nil {
>>>>>>> internal/handler/registrations.go
		log.Println(err)
		//TODO: handle error, doc does not exist
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func ValidateJSON(obj model.Configuration) bool {
	if obj.Country == "" && obj.IsoCode == "" {
		return false
	}
	if len(obj.Feature.TargetCurrencies) == 0 {
		return false
	}

	return true
}

<<<<<<< internal/handler/registrations.go
func (hc *HandlerContext) handlePatch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "provide endpoint with id, when using: "+http.MethodPatch, http.StatusBadRequest)
		return
	}
	changedConfig := make(map[string]interface{})
	err := customjson.Decode(r.Body, &changedConfig)
	if err != nil {
		log.Println(err)
		http.Error(w, "error decoding body", http.StatusInternalServerError)
	}

	doc, err := hc.DB.GetDocByID(id, model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		http.Error(w, "error fetching old configuration", http.StatusInternalServerError)
	}
	mp := doc.Data()
	changedConfig = mergeConfigurations(mp, changedConfig)

	err = hc.DB.OverWriteDocument(doc.Ref, changedConfig)
	if err != nil {
		log.Println(err)
		http.Error(w, "error while merging new config with old", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusAccepted)
}

func mergeConfigurations(oldConfig, changedValues map[string]interface{}) map[string]interface{} {
	result := oldConfig
	for key := range oldConfig {
		for k := range changedValues {
			if strings.EqualFold(key, k) {
				oldSubmap, oldOk := oldConfig[key].(map[string]interface{})
				newSubmap, newOk := changedValues[k].(map[string]interface{})
				if oldOk && newOk {
					subMapMerge := mergeConfigurations(oldSubmap, newSubmap)
					result[key] = subMapMerge
				} else {
					result[key] = changedValues[k]
				}
			}
		}
	}

	return result
}

func (hc *HandlerContext) handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !hc.CheckId(id, model.REGCOLLECTION) {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	isoCode := hc.getIsoCodeFromDoc(id)
	hc.TriggerRelevantWebhooks(isoCode, DELETETCONFIG)

	err := hc.DB.DeleteByID(id, model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

<<<<<<< internal/handler/registrations.go
func (hc *HandlerContext) getIsoCodeFromDoc(id string) string {
	config, _ := hc.DB.GetDocByID(id, model.REGCOLLECTION)
>>>>>>> internal/handler/registrations.go
	val := config.Data()
	return val["IsoCode"].(string)
}
