package notifications

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var webhooks = []model.WebhookRegistration{}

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

	// /dashboard/v1/notifications/{id}
	id := strings.Split(r.URL.Path, "/")[4]

	if id != "" {
		for _, val := range webhooks {
			if val.Id == id {
				customjson.Encode[model.WebhookRegistration](w, &val)
			}
		}
	} else {
		customjson.Encode[[]model.WebhookRegistration](w, &webhooks)
	}
}

func handlePost(w http.ResponseWriter, r *http.Request) {
	webhook := model.WebhookRegistration{}
	err := customjson.Decode(r.Body, &webhook)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusBadRequest)
	}
	docs, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		log.Println(err)
		//TODO: handle error
		return
	}
	webhook.Id = strconv.Itoa(len(docs) + 1)

	db.AddDocumentWithId(webhook, model.NOTIFICATIONCOLLECTION, webhook.Id)
	tmp := struct {
		Id string `json:"id"`
	}{
		Id: webhook.Id,
	}

	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	customjson.Encode[struct {
		Id string `json:"id"`
	}](w, &tmp)
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	id := strings.Split(r.URL.Path, "/")[4]

	if id != "" {
		newLength := 0
		for index, val := range webhooks {
			if id != val.Id {
				webhooks[newLength] = webhooks[index]
				newLength++
			}
		}
		webhooks = webhooks[:newLength]
	} else {
		fmt.Println("No id given")
	}
}

func TriggerRelevantWebhooks(country string, event string) {
	for _, val := range webhooks {
		if country == val.Country && event == val.Event {

			trigger := model.WebhookTrigger{
				Id:      val.Id,
				Country: val.Country,
				Event:   val.Event,
				Time:    time.Now().String(),
			}

			content, err := json.Marshal(trigger)
			if err != nil {
				return
			}

			customhttp.Post(val.Url, content)
		}
	}
}
