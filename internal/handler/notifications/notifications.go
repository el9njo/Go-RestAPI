package notifications

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"
)

// Function written by Torgrim Thorsen
// initialize the package
func init() {
	// Seed rand with time, making it nondeterministic
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

// Runes list of characters to use for ID
var Runes = []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789")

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
		output, err := getWithId(id)
		if err != nil {
			http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
			return
		}
		customjson.Encode[model.WebhookRegistration](w, &output)
	} else {
		output, err := getWithoutId()
		if err != nil {
			http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
			return
		}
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

	webhook.Id = GenerateUID(15)

	_, err = db.AddDocumentWithId(webhook, model.NOTIFICATIONCOLLECTION, webhook.Id)
	if err != nil {
		http.Error(w, "Something went wrong: "+err.Error(), http.StatusInternalServerError)
		return
	}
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

func getWithId(id string) (model.WebhookRegistration, error) {
	webhook, err := db.GetDocByID(id, model.NOTIFICATIONCOLLECTION)
	if err != nil {
		return model.WebhookRegistration{}, err
	}
	values := webhook.Data()

	output := buildWebhook(values)
	return output, nil
}

func getWithoutId() ([]model.WebhookRegistration, error) {
	webhooks, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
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
}
