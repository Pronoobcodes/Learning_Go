package main

import (
	"context"
	"log"
	"net/http"

	"notification-service/internal/config"
	"notification-service/internal/httpapi"
	"notification-service/internal/notification"
	"notification-service/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	notificationStore := store.NewNotificationStore(pool)
	templateStore := store.NewTemplateStore(pool)
	notificationService := notification.NewService(notificationStore, templateStore)
	handler := httpapi.NewNotificationHandler(notificationService)
	router := httpapi.NewRouter(handler)

	log.Printf("API listening on port %s", cfg.Port)

	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}
