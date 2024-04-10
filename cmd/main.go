package main

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/handler/registrations"
	"assignment-2/internal/handler/status"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	creds, _, err := db.Init(false)
	if err != nil {
		log.Println("Error initializing database connection: ", err)
		return
	}

	hc := handler.NewHandlerContext(creds, false)

	port := os.Getenv("PORT")
	if port == "" {
		port = handler.DEFAULTPORT
		log.Println("environment $PORT not set, switching to default")
	}

	status.StartTime = time.Now()

	mux := http.NewServeMux()

	mux.HandleFunc(handler.REGPATH, registrations.DefaultRegistrationHandler)
	mux.HandleFunc(handler.DASHPATH+"{id}", hc.HandleDashboardGet)
	mux.HandleFunc(handler.STATUSPATH, status.GetStatus)

	/*
		http.HandleFunc(handler.REGPATH, registrations.DefaultRegistrationHandler)
		http.HandleFunc(handler.DASHPATH+"", hc.DefaultDashboardHandler)
		http.HandleFunc(handler.STATUSPATH, status.GetStatus)
	*/

	log.Println("Listening on port: " + handler.DEFAULTPORT)
	err = http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Println("Service stopped: ", err)
	}

}
