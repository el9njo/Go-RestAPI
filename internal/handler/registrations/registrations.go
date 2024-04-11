package registrations

import (
	"assignment-2/internal/handler/dashboards"
	"assignment-2/internal/handler/notifications"
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"strconv"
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
	id := GetIdFromUrl(r.URL.Path) // retrieves id, and trims any spaces
	w.Header().Set("content-type", "application/json")
	if id != "" {
		if !notifications.CheckIdForNotifications(id, model.REGCOLLECTION) {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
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
	docs, err := db.GetAllInCollection(model.REGCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}

	lastId := len(docs)
	config.Id = int64(lastId) + 1
	config.LastChange = time.Now()

	notifications.TriggerRelevantWebhooks(config.IsoCode, "REGISTER")

	if !ValidateJSON(config) {
		log.Println("could not validate json object")
		return
	}

	db.AddDocumentWithId(config, model.REGCOLLECTION, strconv.Itoa(int(config.Id)))
	tmp := struct {
		Id         string    `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}{
		Id:         strconv.Itoa(int(config.Id)),
		LastChange: config.LastChange,
	}

	customjson.Encode[struct {
		Id         string    `json:"id"`
		LastChange time.Time `json:"lastChange"`
	}](w, &tmp)
}

func handlePut(w http.ResponseWriter, r *http.Request) {
	id := GetIdFromUrl(r.URL.Path) // retrieves id, and trims any spaces

	if id == "" {
		http.Error(w, "provide an id for the endpoint, or use "+http.MethodPost+" to add new config", http.StatusBadRequest)
		return
	}
	if !notifications.CheckIdForNotifications(id, model.REGCOLLECTION) {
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

}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	id := GetIdFromUrl(r.URL.Path) // retrieves id, and trims any spaces
	if !notifications.CheckIdForNotifications(id, model.REGCOLLECTION) {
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

func GetIdFromUrl(url string) string {
	return strings.Trim(strings.Split(url, "/")[4], " ")
}

func getIsoCodeFromDoc(id string) string {
	config, _ := db.GetDocByID(id, model.REGCOLLECTION)
	val := config.Data()
	return val["IsoCode"].(string)
}
