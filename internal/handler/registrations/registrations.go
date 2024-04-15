package registrations

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/handler/notifications"
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"strings"
	"time"
)

func DefaultRegistrationHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGet(w, r)
	case http.MethodPost:
		handlePost(w, r)
	case http.MethodPut:
		handlePut(w, r)
	case http.MethodPatch:
		handlePatch(w, r)
	case http.MethodDelete:
		handleDelete(w, r)
	default:
		{
			output := "Method not allowed, use one of the following methods:\n"
			output += http.MethodGet + ", " + http.MethodPost + ", " + http.MethodPut + ", " + http.MethodPatch + ", " + http.MethodDelete
			http.Error(w, output, http.StatusNotImplemented)
		}
	}
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.Header().Set("content-type", "application/json")
	if id != "" {
		doc, err := db.GetDocByID(id, model.REGCOLLECTION)
		if err != nil {
			log.Println(err)
			//TODO: handle error
			return
		}

		m := doc.Data()
		config := handler.BuildConfig(m)
		customjson.Encode(w, &config)
		return
	}
	docs, err := db.GetAllInCollection(model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}
	configs := make([]model.Configuration, 0)
	for _, doc := range docs {
		config := handler.BuildConfig(doc.Data())
		configs = append(configs, config)
	}
	customjson.Encode[[]model.Configuration](w, &configs)
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	config := model.Configuration{}

	err := customjson.Decode(r.Body, &config)
	if err != nil {
		log.Println(err)
	}
	config.LastChange = time.Now()
	if !ValidateJSON(config) {
		log.Println("could not validate json object")
		return
	}

	id, err := db.GetLastAddedId(model.REGCOLLECTION)

	if err != nil {
		log.Println(err)
		return
	}

	id++
	config.Id = id
	_, err = db.AddDocument(config, model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		return
	}

	notifications.TriggerRelevantWebhooks(config.IsoCode, "REGISTER")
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

func handlePut(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		http.Error(w, "provide an id for the endpoint, or use "+http.MethodPost+" to add new config", http.StatusBadRequest)
		return
	}
	if !notifications.CheckId(id, model.REGCOLLECTION) {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	newConfig := model.Configuration{}
	err := customjson.Decode(r.Body, &newConfig)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	doc, err := db.GetDocByID(id, model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	m := doc.Data()
	newConfig.Id = m["Id"].(int64)
	newConfig.LastChange = time.Now()

	notifications.TriggerRelevantWebhooks(m["IsoCode"].(string), "CHANGE")

	if !ValidateJSON(newConfig) {
		log.Println("Could not validate configuration")
	}

	if err := db.OverWriteDocument(doc.Ref, newConfig); err != nil {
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

func handlePatch(w http.ResponseWriter, r *http.Request) {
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

	doc, err := db.GetDocByID(id, model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		http.Error(w, "error fetching old configuration", http.StatusInternalServerError)
	}
	mp := doc.Data()
	changedConfig = mergeConfigurations(mp, changedConfig)

	err = db.OverWriteDocument(doc.Ref, changedConfig)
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

func handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !notifications.CheckId(id, model.REGCOLLECTION) {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	isoCode := getIsoCodeFromDoc(id)
	notifications.TriggerRelevantWebhooks(isoCode, "DELETE")

	err := db.DeleteByID(id, model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func getIsoCodeFromDoc(id string) string {
	config, _ := db.GetDocByID(id, model.REGCOLLECTION)
	val := config.Data()
	return val["IsoCode"].(string)
}
