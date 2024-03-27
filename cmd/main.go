package main

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/handler/dashboards"
	"assignment-2/internal/handler/registrations"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"os"
)

type MyObject struct {
	Field1 bool `json:"field1" validate:"required"`
	Field2 bool `json:"field2" validate:"required"`
	// Add more fields as necessary
}

func main() {
	err := db.Init()
	if err != nil {
		log.Println("Error initializing database connection: ", err)
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = handler.DEFAULTPORT
		log.Println("environment $PORT not set, switching to default")
	}

	http.HandleFunc(handler.REGPATH, registrations.DefaultRegistrationHandler)
	http.HandleFunc(handler.DASHPATH, dashboards.DefaultDashboardHandler)

	log.Println("Listening on port: " + handler.DEFAULTPORT)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
