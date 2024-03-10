package main

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/handler/registrations"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = handler.DEFAULTPORT
		log.Println("environment $PORT not set, switching to default")
	}

	http.HandleFunc(handler.REGPATH, registrations.DefaultRegistrationHandler)

	log.Println("Listening on port: " + handler.DEFAULTPORT)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
