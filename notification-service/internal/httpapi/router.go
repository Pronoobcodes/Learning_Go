package httpapi

import (
	"net/http"
)

func NewRouter(handler *NotificationHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /notifications", handler.Create)
	mux.HandleFunc("GET /notifications/{id}", handler.GetByID)
	mux.HandleFunc("GET /notifications", handler.List)
	mux.HandleFunc("POST /templates", handler.CreateTemplate)
	mux.HandleFunc("POST /templates/{name}/render", handler.RenderTemplate)

	return mux
}
