package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/customjson"
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"reflect"
)


func TestBuildWebhookRegistration(t *testing.T) {
	webhookBody := map[string]interface{}{
		"Id":      "bwurOwp85b06ljx",
		"Url":     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
		"Country": "NO",
		"Event":   INVOKEDASHBOARD,
	}

	expectedWebhook := model.WebhookRegistration{
		Id:      "bwurOwp85b06ljx",
		Url:     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
		Country: "NO",
		Event:   INVOKEDASHBOARD,
	}

	webhook := buildWebhook(webhookBody)

	if !reflect.DeepEqual(webhook, expectedWebhook) {
		t.Errorf("BuildWebhook returned unexpected results. Expected %v, Got: %v", expectedWebhook, webhook)
	}
}


func TestNotificationsGet(t *testing.T) {
	expected := []model.WebhookRegistration{
		{
			Id:      "bwurOwp85b06ljx",
			Url:     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
			Country: "NO",
			Event:   INVOKEDASHBOARD,
		},
	}

	url := NOTIFPATH
	ww := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, url, nil)

	mux.ServeHTTP(ww, req)
	log.Println(ww.Body.String())
	got := []model.WebhookRegistration{}
	customjson.Decode(ww.Body, &got)

	if expected[0].Id != got[0].Id {
		t.Errorf("Expected Id: %v, but got: %v", expected[0].Id, got[0].Id)
	}
	if expected[0].Url != got[0].Url {
		t.Errorf("Expected Id: %v, but got: %v", expected[0].Url, got[0].Url)
	}
	if expected[0].Country != got[0].Country {
		t.Errorf("Expected Id: %v, but got: %v", expected[0].Country, got[0].Country)
	}
	if expected[0].Event != got[0].Event {
		t.Errorf("Expected Id: %v, but got: %v", expected[0].Event, got[0].Event)
	}
}

func TestNotificationsPost(t *testing.T) {
	id := MockGenerateUID()
	expected := struct {
		Id string `json:"id"`
	}{
		Id: id,
	}
	config := model.WebhookRegistration{
		Url:     "https://webhook.site/5a7ba251-1c2d-4ae6-acc0-52df8101dd9b",
		Country: "NO",
		Event:   INVOKEDASHBOARD,
	}
	url := NOTIFPATH
	body, _ := json.Marshal(config)
	req := httptest.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	ww := httptest.NewRecorder()

	mux.ServeHTTP(ww, req)

	got := struct {
		Id string `json:"id"`
	}{}
	customjson.Decode[struct {
		Id string `json:"id"`
	}](ww.Body, &got)

	if got.Id != expected.Id {
		t.Errorf("Expected Id: %v, but got: %v", expected.Id, got.Id)
	}
}

func MockGenerateUID() string {
	return "bwurOwp85b06ljx"
}

func TestNotificationsDelete(t *testing.T) {
	url := NOTIFPATH + "/bwurOwp85b06ljx"

	req := httptest.NewRequest(http.MethodDelete, url, nil)
	ww := httptest.NewRecorder()

	mux.ServeHTTP(ww, req)
	if ww.Result().StatusCode != http.StatusNoContent {
		t.Log(ww.Body.String())
		t.Errorf("Expected statuscode: %v, but got: %v", http.StatusNoContent, ww.Result().StatusCode)
	}
}

func TestNotificationsTriggerRelevantWebhooks(t *testing.T) {
	//var response io.Reader

	registerdTestWebhooks := []model.WebhookRegistration{
		{
			Id:      "LkJs2daJ4kH73uB",
			Url:     WEBHOOKCLIENTENDPOINT,
			Country: "SE",
			Event:   CHANGECONFIG,
		},
		{
			Id:      "bwurOwp85b06ljx",
			Url:     WEBHOOKCLIENTENDPOINT,
			Country: "NO",
			Event:   INVOKEDASHBOARD,
		},
	}

	expected := model.WebhookTrigger{
		Id:      "bwurOwp85b06ljx",
		Country: "NO",
		Event:   INVOKEDASHBOARD,
		Time:    MockTimeDotNow().Format("20060102 15:04"),
	}

	trigger := map[string]interface{}{
		"Country": "NO",
		"Event":   INVOKEDASHBOARD,
		"Time":    MockTimeDotNow().Format("20060102 15:04"),
	}

	for _, val := range registerdTestWebhooks {
		if test := trigger["Country"]; test != nil {
			if trigger["Country"].(string) == val.Country && trigger["Event"].(string) == val.Event {
				content, er := buildTriggerOutput(trigger, MockTimeDotNow())
				if er != nil {
					log.Println(er)
					return
				}
				res, er := customhttp.Post(val.Url, content)
				if er != nil {
					log.Println(er)
					return
				}

				got := model.WebhookTrigger{}
				err := customjson.Decode[model.WebhookTrigger](res.Body, &got)
				if err != nil {
					log.Println(err)
					return
				}

				if got.Id != expected.Id {
					t.Errorf("Expected Id: %v, but got: %v", expected.Id, got.Id)
				}
				if got.Country != expected.Country {
					t.Errorf("Expected Id: %v, but got: %v", expected.Country, got.Country)
				}
				if got.Event != expected.Event {
					t.Errorf("Expected Id: %v, but got: %v", expected.Event, got.Event)
				}
				if got.Time != expected.Time {
					t.Errorf("Expected Id: %v, but got: %v", expected.Time, got.Time)
				}

			}
		}
	}
}

func MockTimeDotNow() time.Time {
	return time.Date(2024, 02, 23, 06, 23, 25, 13, time.Local)
}

func TestBuildWebhook(t *testing.T) {
	expected := model.WebhookRegistration{
		Id:      "bwurOwp85b06ljx",
		Url:     WEBHOOKCLIENTENDPOINT,
		Country: "NO",
		Event:   INVOKEDASHBOARD,
	}

	testWebhook := map[string]interface{}{
		"Id":      "bwurOwp85b06ljx",
		"Url":     WEBHOOKCLIENTENDPOINT,
		"Country": "NO",
		"Event":   INVOKEDASHBOARD,
	}

	got := buildWebhook(testWebhook)

	if got.Id != expected.Id {
		t.Errorf("Expected Id: %v, but got: %v", expected.Id, got.Id)
	}
	if got.Url != expected.Url {
		t.Errorf("Expected Id: %v, but got: %v", expected.Url, got.Url)
	}
	if got.Country != expected.Country {
		t.Errorf("Expected Id: %v, but got: %v", expected.Country, got.Country)
	}
	if got.Event != expected.Event {
		t.Errorf("Expected Id: %v, but got: %v", expected.Event, got.Event)
	}
}

func TestBuildTriggerOutput(t *testing.T) {
	expected := model.WebhookTrigger{
		Id:      "bwurOwp85b06ljx",
		Country: "NO",
		Event:   INVOKEDASHBOARD,
		Time:    MockTimeDotNow().Format("20060102 15:04"),
	}

	testWebhookTrigger := map[string]interface{}{
		"Id":      "bwurOwp85b06ljx",
		"Country": "NO",
		"Event":   INVOKEDASHBOARD,
	}

	got, _ := buildTriggerOutput(testWebhookTrigger, MockTimeDotNow())

	content, _ := json.Marshal(expected)

	if !bytes.Equal(got, content) {
		t.Errorf("Expected Id: %v, but got: %v", content, got)
	}
}
