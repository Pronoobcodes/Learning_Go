package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"notification-service/internal/config"
	"notification-service/internal/notification"
	"notification-service/internal/store"
	"notification-service/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer cancel()

	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	notificationStore := store.NewNotificationStore(pool)
	templateStore := store.NewTemplateStore(pool)
	notificationService := notification.NewService(notificationStore, templateStore)

	sender := notification.NewLogSender()
	sender.ShouldFail = false
	notificationWorker := worker.NewWorker(notificationService, sender)

	notificationWorker.Run(ctx)
}
