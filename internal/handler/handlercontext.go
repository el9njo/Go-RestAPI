package handler

import (
	"assignment-2/pkg/customhttp"
	"assignment-2/pkg/db"
)

/*
type HContext interface {
	DefaultDashboardHandler(w http.ResponseWriter, r *http.Request)
	HandleDashboardGet(w http.ResponseWriter, r *http.Request)
}
*/

type HandlerContext struct {
	Client customhttp.HTTPClient
	DB     db.DBContext
}

func NewHandlerContext(db *db.DBContext, testing bool) HandlerContext {
	new := HandlerContext{}

	if !testing {
		new.Client = &customhttp.CustomClient{}
		new.DB = *db
	} else {
		new.Client = &customhttp.MockClient{}
		new.DB = *db
	}

	return new
}
