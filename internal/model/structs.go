package model

import "time"

//representing a configuration of a dashboard
type Configuration struct {
	Id 			int64						`json:"id,omitempty"`
	Country 	string 						`json:"country,omitempty"`
	IsoCode 	string 						`json:"isoCode,omitempty"`
	Feature 	map[string]interface{} 		`json:"features"`
	LastChange  time.Time					`json:"lastChange,omitempty"`
}

//representing features for a dashboard
type Features struct {
	Temperature 	 bool		`json:"temperature"`
	Precipiation 	 bool		`json:"precipiation"`
	Capital			 bool		`json:"capital"`
	Coordinates		 bool		`json:"coordinates"`
	Population		 bool		`json:"population"`
	Area 			 bool		`json:"area"`
	TargetCurrencies []string	`json:"targetCurrencies"`
}

//representing the dashboard response
type Dashboard struct {
	Country 		string 			`json:"country,omitempty"`
	IsoCode		 	string 			`json:"isoCode,omitempty"`
	Feats			Feats			`json:"features"`
	LastRetrieval   time.Time		`json:"lastRetrieval"`
}

type Feats struct {
	Temperature 		float64					`json:"temperature,omitempty"`
	Precipiation		float64					`json:"precipiation,omitempty"`
	Capital				string					`json:"capital,omitempty"`
	Coordinates			Coordinate				`json:"coordinates,omitempty"`
	Population			int						`json:"population,omitempty"`
	Area				float64					`json:"area,omitempty"`
	TargetCurrencies	map[string]float64		`json:"targetCurrencies,omitempty"`
}

type Coordinate struct {
	Latitude	float64			`json:"latitude,omitempty"`
	Longitude	float64			`json:"longitude,omitempty"`
}