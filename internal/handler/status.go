package handler

import (
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

var StartTime time.Time // Global variable that stores the start time of the application.

// GetStatus is an HTTP handler that responds with the current status of the application.
func (hc *HandlerContext) GetStatus(w http.ResponseWriter, r *http.Request) {
	result := model.StatusResponse{} // Initializing a StatusResponse object.
	setResult(&result, hc)           // Populating the result with the status of various APIs and system components.
	returnRequest(w, result)         // Sending the populated result back to the client.
}

// setResult populates the given StatusResponse with the status of APIs, database, and other components.
func setResult(result *model.StatusResponse, hc *HandlerContext) {
	result.CountriesAPI = getEndpointStatusCode(COUNTRIESAPI + "/name/norge")
	result.CurrencyAPI = getEndpointStatusCode(CURRENCYAPI + "/NOK")
	result.MeteoAPI = getEndpointStatusCode(WEATHERAPI)
	result.NotificationDB = hc.checkDatabaseStatus()
	result.Webhooks = hc.getWebhookCount()
	result.Uptime = time.Since(StartTime).Round(time.Millisecond * 10).Seconds() //Calculating the uptime in seconds.
	result.Version = VERSION
}

// getEndpointStatusCode makes an HTTP GET request to the specified URL and returns the HTTP status code.
func getEndpointStatusCode(url string) int {
	response, err := http.Get(url) // Making an HTTP GET request to the URL.
	if err != nil {
		log.Printf("\nFailed to make the request to :%s error: %v", url, err) // Logging an error if the request fails.
		return 0
	}
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			log.Printf("Failed to close response body: %v", err) // Ensuring that the response body is closed.
		}
	}(response.Body)
	return response.StatusCode // Returning the HTTP status code.
}

// returnRequest sets the HTTP header and writes the response as JSON.
func returnRequest(w http.ResponseWriter, resultingStruct model.StatusResponse) {
	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	customjson.Encode[model.StatusResponse](w, &resultingStruct)
}

// getWebhookCount fetches the count of webhooks from the database.
func (hc *HandlerContext) getWebhookCount() int {
	webhooks, err := hc.DB.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		fmt.Println("Error fetching number of webhooks", err)
		return 0
	}
	length := int(len(webhooks))
	return length
}

// checkDatabaseStatus checks the status of the database by attempting to fetch from it.
func (hc *HandlerContext) checkDatabaseStatus() int {
	_, err := hc.DB.GetAllInCollection(model.NOTIFICATIONCOLLECTION) // Attempting to fetch from the database.
	if err != nil {
		return http.StatusInternalServerError // Return Internal Server Error status if there is an issue.
	}
	return http.StatusOK // Return OK status if the fetch is successful.
}
