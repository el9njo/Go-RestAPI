package handler

import (
	"assignment-2/internal/model"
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
