package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestBuildWebhookRegistration(t *testing.T) {
	webhookBody := map[string]interface{}{
		"Id":      "bwurOwp85b06ljx",
		"Url":     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
		"Country": "NO",
		"EVENT":   INVOKEDASHBOARD,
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
	log.Println()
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
