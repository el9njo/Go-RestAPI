package notifications

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/db"
	"github.com/weathersource/go-mockfs"
	"log"
	"net/http/httptest"
	"reflect"
	"testing"
)

type Test struct {
	name       string
	response   *model.WebhookRegistration
	statusCode int
}

var servers []*httptest.Server

var hc *handler.HandlerContext
var firestoreMock *mockfs.MockServer

func TestMain(m *testing.M) {
	// Populate a mock document "b" in collection "C"
	dbCTX, fsServer, err := db.Init(true)
	firestoreMock = fsServer
	if err != nil {
		log.Fatal("Could not create mock services... try again")
		return
	}
	hc = handler.NewHandlerContext(dbCTX, true)
	m.Run()
}

func TestBuildWebhookRegistration(t *testing.T) {
	webhookBody := map[string]interface{}{
		"Id":      "bwurOwp85b06ljx",
		"Url":     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
		"Country": "NO",
		"EVENT":   handler.INVOKEDASHBOARD,
	}

	expectedWebhook := model.WebhookRegistration{
		Id:      "bwurOwp85b06ljx",
		Url:     "https://webhook.site/16f59326-bf42-4a09-8bdc-fe223ed27fff",
		Country: "NO",
		Event:   handler.INVOKEDASHBOARD,
	}

	webhook := buildWebhook(webhookBody)

	if !reflect.DeepEqual(webhook, expectedWebhook) {
		t.Errorf("BuildWebhook returned unexpected results. Expected %v, Got: %v", expectedWebhook, webhook)
	}
}
