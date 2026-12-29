package httpapi

import (
	"net/http"
)

func NewRouter(handler *NotificationHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /notifications", handler.Create)

	return mux
}
