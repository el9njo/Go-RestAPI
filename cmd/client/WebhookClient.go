package main

import (
	"assignment-2/internal/handler"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func WebhookHandler(w http.ResponseWriter, r *http.Request) {

	// Simply print body
	content, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error when reading body: "+err.Error(), http.StatusBadRequest)
		return
	}
	log.Println("Received invocation with method " + r.Method + " and body: " + string(content))

	// Writing response
	w.Header().Add("content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = fmt.Fprint(w, string(content))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println("Something went wrong when sending response: " + err.Error())
	}
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = handler.WEBHOOKCLIENTPORT
		log.Println("environment $PORT not set, switching to default")
	}

	// Environment variable constant for PaaS support
	PORT := "PORT"
	if os.Getenv(PORT) != "" {
		port = os.Getenv(PORT)
	}

	http.HandleFunc(handler.WEBHOOKCLIENT, WebhookHandler)

	log.Println("Listening on port: " + port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Println("Service stopped: ", err)
	}
}
