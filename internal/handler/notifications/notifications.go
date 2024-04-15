package notifications

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

func DefaultNotificationHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGet(w, r)
	case http.MethodPost:
		handlePost(w, r)
	case http.MethodDelete:
		handleDelete(w, r)
	default:
		{
			output := "Method not allowed, use one of the following methods:\n"
			output += http.MethodGet + ", " + http.MethodPost + ", " + http.MethodDelete
			http.Error(w, output, http.StatusNotImplemented)
		}
	}
}

func handleGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	w.Header().Set("content-type", "application/json")

	if id != "" {
		output := getWithId(id)
		customjson.Encode[model.WebhookRegistration](w, &output)
	} else {
		output := getWithoutId()
		customjson.Encode[[]model.WebhookRegistration](w, &output)
	}
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	webhook := model.WebhookRegistration{}
	err := customjson.Decode(r.Body, &webhook)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusBadRequest)
		return
	}
	if !checkEvent(webhook.Event) {
		http.Error(w, "Invalid event", http.StatusBadRequest)
		return
	}

	id, err := db.GetLastAddedId(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	}

	id++
	webhook.Id = id

	_, err = db.AddDocument(webhook, model.NOTIFICATIONCOLLECTION)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	}
	outputId := struct {
		Id string `json:"id"`
	}{
		Id: strconv.Itoa(int(webhook.Id)),
	}

	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	customjson.Encode[struct {
		Id string `json:"id"`
	}](w, &outputId)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id != "" {
		err := db.DeleteByID(id, model.NOTIFICATIONCOLLECTION)
		if err != nil {
			http.Error(w, "Error while trying to delete specified webhook", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	} else {
		http.Error(w, "No ID given", http.StatusBadRequest)
	}
}

func TriggerRelevantWebhooks(country string, event string) {
	webhooks, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		log.Println("Error while fetching all webhooks from database")
		return
	}

	for _, webhook := range webhooks {
		values := webhook.Data()

		if country == values["Country"].(string) && event == values["Event"].(string) {
			content := buildTriggerOutput(values)
			customhttp.Post(values["Url"].(string), content)
		}
	}
}

func getWithId(id string) model.WebhookRegistration {
	webhook, err := db.GetDocByID(id, model.NOTIFICATIONCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	values := webhook.Data()

	output := buildWebhook(values)
	return output
}

func getWithoutId() []model.WebhookRegistration {
	webhooks, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
	}
	outputs := make([]model.WebhookRegistration, 0)
	for _, webhook := range webhooks {
		values := webhook.Data()

		output := buildWebhook(values)
		outputs = append(outputs, output)
	}
	return outputs
}

func buildWebhook(values map[string]interface{}) model.WebhookRegistration {
	output := model.WebhookRegistration{
		Id:      values["Id"].(int64),
		Url:     values["Url"].(string),
		Country: values["Country"].(string),
		Event:   values["Event"].(string),
	}
	return output
}

func buildTriggerOutput(values map[string]interface{}) []byte {
	trigger := model.WebhookTrigger{
		Id:      values["Id"].(int64),
		Country: values["Country"].(string),
		Event:   values["Event"].(string),
		Time:    time.Now().String(),
	}
	content, _ := json.Marshal(trigger)
	return content
}

func checkEvent(event string) bool {
	switch event {
	case handler.REGISTERCONFIG:
		return true
	case handler.CHANGECONFIG:
		return true
	case handler.DELETETCONFIG:
		return true
	case handler.INVOKEDASHBOARD:
		return true
	default:
		return false
	}
}
