package model

import "time"

// representing a configuration of a dashboard
type Configuration struct {
	Id         int       `json:"id,omitempty"`
	Country    string    `json:"country,omitempty"`
	IsoCode    string    `json:"isoCode,omitempty"`
	Feature    Features  `json:"features"`
	LastChange time.Time `json:"lastChange,omitempty"`
}

// representing features for a dashboard
type Features struct {
	Temperature      bool     `json:"temperature"`
	Precipiation     bool     `json:"precipiation"`
	Capital          bool     `json:"capital"`
	Coordinates      bool     `json:"coordinates"`
	Population       bool     `json:"population"`
	Area             bool     `json:"area"`
	TargetCurrencies []string `json:"targetCurrencies"`
}

type StatusResponse struct {
	CountriesAPI   int     `json:"countriesapi"`
	MeteoAPI       int     `json:"meteoapi"`
	CurrencyAPI    int     `json:"currencyapi"`
	NotificationDB int     `json:"notificationdb"`
	Webhooks       float64 `json:"webhooks"`
	Version        string  `json:"version"`
	Uptime         string  `json:"uptime"`
}
