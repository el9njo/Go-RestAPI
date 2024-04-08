package handler

import (
	"assignment-2/pkg/db"
	"net/http"
)
/*
type HContext interface {
	DefaultDashboardHandler(w http.ResponseWriter, r *http.Request)
	HandleDashboardGet(w http.ResponseWriter, r *http.Request)
}
*/

type HandlerContext struct {
	Client http.Client
	DB     db.DBContext

}

func NewHandlerContext(db *db.DBContext, testing bool) HandlerContext{
	new := HandlerContext{}

	if !testing{
		new.Client = http.Client{}
		new.DB = *db
	}
	
	return new
}