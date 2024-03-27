package registrations

import (
	"assignment-2/internal/handler/dashboards"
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
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ") // retrieves id, and trims any spaces

	if id == "" {
		doc, err := db.GetDocByID(id, model.REGCOLLECTION)
		if err != nil {
			log.Println(err)
			//TODO: handle error
			return
		}

		m := doc.Data()
		config := dashboards.BuildConfig(m)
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
		config := dashboards.BuildConfig(doc.Data())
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
	config.Id = 2
	config.LastChange = time.Now()

	db.AddDocument(config, model.REGCOLLECTION)
}

func handlePut(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ")

	if id == "" {
		http.Error(w, "provide an id for the endpoint, or use"+http.MethodPost+"to add new config", http.StatusBadRequest)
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
	if err := doc.DataTo(newConfig); err != nil {
		log.Println(err)
		//TODO: handle error, doc does not exist
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func handlePatch(w http.ResponseWriter, r *http.Request) {

}

func handleDelete(w http.ResponseWriter, r *http.Request) {

}
