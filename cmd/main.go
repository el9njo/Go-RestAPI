package main

import (
	"assignment-2/internal/handler"
	"assignment-2/pkg/db"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	// Initialize database connection with settings (non-production mode specified here as false).
	creds, err := db.Init(false)
	if err != nil {
		log.Println("Error initializing database connection: ", err)
		return // Exit the program if database initialization fails.
	}
	// Create a new handler context using the database credentials and non-production mode.
	hc := handler.NewHandlerContext(creds, false)

	// Retrieve the port from environment variables or use default if none is set.
	port := os.Getenv("PORT")
	if port == "" {
		port = handler.DEFAULTPORT
		log.Println("environment $PORT not set, switching to default")
	}

	// Set the start time for the server used for uptime calculations.
	handler.StartTime = time.Now()

	// Create a new HTTP serve mux, which is a HTTP request router.
	mux := http.NewServeMux()

	// Define route handlers for various application endpoints.
	mux.HandleFunc(handler.REGPATH, hc.DefaultRegistrationHandler)
	mux.HandleFunc(handler.REGPATH+"{id}", hc.DefaultRegistrationHandler)
	mux.HandleFunc(handler.DASHPATH+"{id}", hc.HandleDashboardGet)
	mux.HandleFunc(handler.NOTIFPATH, hc.DefaultNotificationHandler)
	mux.HandleFunc(handler.STATUSPATH, hc.GetStatus)

	// Log that the server is starting to listen on the specified port.
	log.Println("Listening on port: " + handler.DEFAULTPORT)

	// Start the HTTP server with the configured routes and port.
	err = http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Println("Service stopped: ", err)
	}

}
