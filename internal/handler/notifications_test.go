package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var idForTest string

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

func TestNotificationsPost(t *testing.T) {
	config := model.WebhookRegistration{
		Url:     WEBHOOKCLIENTENDPOINT,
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

	fmt.Println(got.Id)

	if got.Id == "" {
		t.Errorf("Got id: %v, but expected id to not be empty", got.Id)
	}
	if len(got.Id) != 15 {
		t.Errorf("Got id with length of: %v, but expected id with length of: %v", len(got.Id), 15)
	}
	idForTest = got.Id
}

func TestNotificationsGet(t *testing.T) {
	expected := []model.WebhookRegistration{
		{
			Id:      "vyyxTBoHw7E5YJZ",
			Url:     WEBHOOKCLIENTENDPOINT,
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

func MockGenerateUID() string {
	return "bwurOwp85b06ljx"
}

func TestNotificationsTriggerRelevantWebhooks(t *testing.T) {
	content := map[string]interface{}{
		"Country": "NO",
		"Event":   INVOKEDASHBOARD,
		"Time":    MockTimeDotNow(),
	}

	hc.TriggerRelevantWebhooks(content["Country"].(string), content["Event"].(string), content["Time"].(time.Time))
}

func TestNotificationsDelete(t *testing.T) {
	id := idForTest
	url := NOTIFPATH + id

	req := httptest.NewRequest(http.MethodDelete, url, nil)
	ww := httptest.NewRecorder()

	mux.ServeHTTP(ww, req)
	if ww.Result().StatusCode != http.StatusNoContent {
		t.Log(ww.Body.String())
		t.Errorf("Expected statuscode: %v, but got: %v", http.StatusNoContent, ww.Result().StatusCode)
	}
}

func MockTimeDotNow() time.Time {
	return time.Date(2024, 02, 23, 06, 23, 25, 13, time.Local)
}
