package notifications

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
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
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ")
	w.Header().Set("content-type", "application/json")

	if id != "" {
		if !CheckIdForNotifications(id, model.NOTIFICATIONCOLLECTION) {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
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
	webhook.Id, err = NextFreeId(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	}

	db.AddDocumentWithId(webhook, model.NOTIFICATIONCOLLECTION, strconv.Itoa(int(webhook.Id)))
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
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ")

	if id != "" {
		if !CheckIdForNotifications(id, model.NOTIFICATIONCOLLECTION) {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}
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
	case "REGISTER":
		return true
	case "CHANGE":
		return true
	case "DELETE":
		return true
	case "INVOKE":
		return true
	default:
		return false
	}
}

func CheckIdForNotifications(id string, collection string) bool {
	webhooks, _ := db.GetAllInCollection(collection)

	for _, webhook := range webhooks {
		values := webhook.Data()
		idInt, err := strconv.Atoi(id)
		if err != nil {
			return false
		}
		if int64(idInt) == values["Id"].(int64) {
			return true
		}
	}
	return false
}

func NextFreeId(collection string) (int64, error) {
	docs, err := db.GetAllInCollection(collection)
	if err != nil {
		return -1, err
	}

	i := 0
	for _, doc := range docs {
		values := doc.Data()
		id := values["Id"].(int64)
		newDocId := int64(i) + 1
		if len(strconv.Itoa(int(newDocId))) < len(strconv.Itoa(int(id))) {
			i--
		} else if newDocId != id {
			return newDocId, nil
		}
		i++
	}
	lastId := len(docs)
	newDocId := int64(lastId) + 1
	return newDocId, nil
}
