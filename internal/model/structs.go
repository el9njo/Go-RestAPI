package model

import (
	"time"
)

// representing a configuration of a dashboard
type Configuration struct {
	Id         int64     `json:"id,omitempty" firestore:"id"`
	Country    string    `json:"country,omitempty"`
	IsoCode    string    `json:"isoCode,omitempty"`
	Feature    Feature   `json:"feature,omitempty"`
	LastChange time.Time `json:"lastChange,omitempty"`
}

// representing features for a dashboard
type Feature struct {
	Temperature      bool     `json:"temperature"`
	Precipitation    bool     `json:"precipitation"`
	Capital          bool     `json:"capital"`
	Coordinates      bool     `json:"coordinates"`
	Population       bool     `json:"population"`
	Area             bool     `json:"area"`
	TargetCurrencies []string `json:"targetCurrencies"`
}

type StatusResponse struct {
	CountriesAPI   int     `json:"countries_api"`
	MeteoAPI       int     `json:"meteo_api"`
	CurrencyAPI    int     `json:"currency_api"`
	NotificationDB int     `json:"notification_db"`
	Webhooks       int     `json:"webhooks"`
	Version        string  `json:"version"`
	Uptime         float64 `json:"uptime"`
}

// representing the dashboard response
type Dashboard struct {
	Country       string    `json:"country,omitempty"`
	IsoCode       string    `json:"isoCode,omitempty"`
	Feats         Feats     `json:"features"`
	LastRetrieval time.Time `json:"lastRetrieval"`
}

type Feats struct {
	Temperature      float64            `json:"temperature,omitempty"`
	Precipitation     float64            `json:"precipitation,omitempty"`
	Capital          string             `json:"capital,omitempty"`
	Coordinates      map[string]float64 `json:"coordinates,omitempty"`
	Population       int                `json:"population,omitempty"`
	Area             float64            `json:"area,omitempty"`
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"`
}
type CountriesAPIResponse struct {
	Population int                    `json:"population"`
	Area       float64                `json:"area"`
	Capital    []string               `json:"capital"`
	IsoCode    string                 `json:"cca2"`
	Name       map[string]interface{} `json:"name"`
	Mp         map[string]interface{} `json:"currencies"`
	Latlng     []float64              `json:"latlng"`
}

type WebhookRegistration struct {
	Id      string `json:"id"`
	Url     string `json:"url"`
	Country string `json:"country"`
	Event   string `json:"event"`
}

// representing information about webhook trigger
type WebhookTrigger struct {
	Id      string `json:"id"`
	Country string `json:"country"`
	Event   string `json:"event"`
	Time    string `json:"time"`
}
