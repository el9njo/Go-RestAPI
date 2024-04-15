package status

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/customjson"
	"assignment-2/pkg/db"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

var StartTime time.Time

func GetStatus(w http.ResponseWriter, r *http.Request) {
	result := model.StatusResponse{}
	setResult(&result)
	returnRequest(w, result)
}

func setResult(result *model.StatusResponse) {
	result.CountriesAPI = getEndpointStatusCode(handler.COUNTRIESAPI + "name/norge")
	result.CurrencyAPI = getEndpointStatusCode(handler.CURRENCYAPI + "nok")
	result.MeteoAPI = getEndpointStatusCode(handler.WEATHERAPI)
	//result.NotificationDB = getEndpointStatusCode()
	result.Webhooks = getWebhookCount()
	result.Uptime = time.Since(StartTime).Round(time.Millisecond * 10).Seconds()
	result.Version = handler.VERSION
}

func getEndpointStatusCode(url string) int {
	response, err := http.Get(url)
	if err != nil {

		log.Printf("\nFailed to make the request to :%s error: %v", url, err)
		return 0
	}
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			log.Printf("Failed to close response body: %v", err)
		}
	}(response.Body)
	return response.StatusCode
}

func returnRequest(w http.ResponseWriter, resultingStruct model.StatusResponse) {
	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	customjson.Encode[model.StatusResponse](w, &resultingStruct)
}

func getWebhookCount() int {
	webhooks, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		fmt.Println("Error fetching number of webhooks", err)
		return 0
	}
	length := int(len(webhooks))
	return length
}
func checkDatabaseStatus() int {
	_, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		return http.StatusInternalServerError
	}

	return http.StatusOK
}
