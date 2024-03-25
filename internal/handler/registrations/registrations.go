package registrations

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"log"
	"net/http"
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

}

func handlePatch(w http.ResponseWriter, r *http.Request) {

}

func handleDelete(w http.ResponseWriter, r *http.Request) {

}
