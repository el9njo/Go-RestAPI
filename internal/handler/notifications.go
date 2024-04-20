package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"
)

<<<<<<< internal/handler/notifications.go
// Function written by Torgrim Thorsen
// initialize the package
func init() {
	// Seed rand with time, making it nondeterministic
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

// Runes list of characters to use for ID
var Runes = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")

func (hc *HandlerContext) DefaultNotificationHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		hc.handleNotificationsGet(w, r)
	case http.MethodPost:
		hc.handleNotificationsPost(w, r)
	case http.MethodDelete:
		hc.handleNotificationsDelete(w, r)
>>>>>>> internal/handler/notifications.go
	default:
		{
			output := "Method not allowed, use one of the following methods:\n"
			output += http.MethodGet + ", " + http.MethodPost + ", " + http.MethodDelete
			http.Error(w, output, http.StatusNotImplemented)
		}
	}
}

<<<<<<< internal/handler/notifications.go
func (hc *HandlerContext) handleNotificationsGet(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ")
	w.Header().Set("content-type", "application/json")

	if id != "" {
		output, err := hc.getWithId(id)
		if err != nil {
			http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
			return
		}
		customjson.Encode[model.WebhookRegistration](w, &output)
	} else {
		output, err := hc.getWithoutId()
		if err != nil {
			http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
			return
		}
>>>>>>> internal/handler/notifications.go
		customjson.Encode[[]model.WebhookRegistration](w, &output)
	}
}

<<<<<<< internal/handler/notifications.go
func (hc *HandlerContext) handleNotificationsPost(w http.ResponseWriter, r *http.Request) {
>>>>>>> internal/handler/notifications.go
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

<<<<<<< internal/handler/notifications.go
	webhook.Id = GenerateUID(15)

	_, err = hc.DB.AddDocumentWithId(webhook, model.NOTIFICATIONCOLLECTION, webhook.Id)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	}

>>>>>>> internal/handler/notifications.go
	outputId := struct {
		Id string `json:"id"`
	}{
		Id: webhook.Id,
	}

	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	customjson.Encode[struct {
		Id string `json:"id"`
	}](w, &outputId)
}

<<<<<<< internal/handler/notifications.go
func (hc *HandlerContext) handleNotificationsDelete(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.Split(r.URL.Path, "/")[4], " ")
>>>>>>> internal/handler/notifications.go

	if id != "" {
		err := hc.DB.DeleteByID(id, model.NOTIFICATIONCOLLECTION)
		if err != nil {
			http.Error(w, "Error while trying to delete specified webhook", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	} else {
		http.Error(w, "No ID given", http.StatusBadRequest)
	}
}

func (hc *HandlerContext) TriggerRelevantWebhooks(country string, event string) {
	webhooks, err := hc.DB.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		log.Println("Error while fetching all webhooks from database")
		return
	}

	for _, webhook := range webhooks {
		values := webhook.Data()

		if country == values["Country"].(string) && event == values["Event"].(string) {
			content, er := buildTriggerOutput(values)
			if er != nil {
				log.Println(er)
				return
			}
			_, er = customhttp.Post(values["Url"].(string), content)
			if er != nil {
				log.Println(er)
				return
			}
		}
	}
}

<<<<<<< internal/handler/notifications.go
func (hc *HandlerContext) getNotificationsWithId(id string) (model.WebhookRegistration, error) {
	webhook, err := hc.DB.GetDocByID(id, model.NOTIFICATIONCOLLECTION)
>>>>>>> internal/handler/notifications.go
	if err != nil {
		return model.WebhookRegistration{}, err
	}
	values := webhook.Data()

	output := buildWebhook(values)
	return output, nil
}

<<<<<<< internal/handler/notifications.go
func (hc *HandlerContext) getNotificationsWithoutId() ([]model.WebhookRegistration, error) {
	webhooks, err := hc.DB.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
>>>>>>> internal/handler/notifications.go
	if err != nil {
		return nil, err
	}
	outputs := make([]model.WebhookRegistration, 0)
	for _, webhook := range webhooks {
		values := webhook.Data()

		output := buildWebhook(values)
		outputs = append(outputs, output)
	}
	return outputs, nil
}

func buildWebhook(values map[string]interface{}) model.WebhookRegistration {
	output := model.WebhookRegistration{
		Id:      values["Id"].(string),
		Url:     values["Url"].(string),
		Country: values["Country"].(string),
		Event:   values["Event"].(string),
	}
	return output
}

func buildTriggerOutput(values map[string]interface{}) ([]byte, error) {
	trigger := model.WebhookTrigger{
		Id:      values["Id"].(string),
		Country: values["Country"].(string),
		Event:   values["Event"].(string),
		Time:    time.Now().String(),
	}
	content, err := json.Marshal(trigger)
	if err != nil {
		return nil, err
	}
	return content, nil
}

func checkEvent(event string) bool {
	switch event {
	case REGISTERCONFIG:
		return true
	case CHANGECONFIG:
		return true
	case DELETETCONFIG:
		return true
	case INVOKEDASHBOARD:
		return true
	default:
		return false
	}
}

<<<<<<< internal/handler/notifications.go
// Function written by Torgrim Thorsen:

// GenerateUID returns a Unique Identifier that is 'n' long
func GenerateUID(n int) string {
	// Make a slice that is 'n' long
	b := make([]rune, n)
	//loop through the slice and insert a random character at each index
	for i := range b {
		b[i] = Runes[rand.Intn(len(Runes))]
	}
	// concatenate the slice to string
	return string(b)
>>>>>>> internal/handler/notifications.go
}
