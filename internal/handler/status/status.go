package status

import (
	"assignment-2/internal/handler"
	"assignment-2/internal/model"
	"assignment-2/pkg/db"
	"encoding/json"
	"fmt"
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
	docs, err := db.GetAllInCollection(model.NOTIFICATIONCOLLECTION)
	if err != nil {
		fmt.Println("Error fetching number of webhooks", err)
		return
	}
	length := len(docs)

	result.CountriesAPI = getEndpointStatusCode(handler.COUNTRIESAPI + "name/norge")
	result.CurrencyAPI = getEndpointStatusCode(handler.CURRENCYAPI + "nok")
	result.MeteoAPI = getEndpointStatusCode(handler.WEATHERAPI)
	//result.NotificationDB = getEndpointStatusCode(handler.NOTIFPATH)
	result.Webhooks = float64(length)
	result.Uptime = time.Since(StartTime).String()
	result.Version = handler.VERSION
}

func getEndpointStatusCode(url string) int {
	response, err := http.Get(url)
	if err != nil {
		log.Printf("\nFailed to make the request to :%s error: %v", url, err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func returnRequest(w http.ResponseWriter, resultingStruct model.StatusResponse) {
	jsondata, err := json.Marshal(resultingStruct)
	if err != nil {
		http.Error(w, "Error parsing output to json contact service administrator", http.StatusInternalServerError)
		log.Println("Error parsing output to json: " + err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(jsondata)
}
