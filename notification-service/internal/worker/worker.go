package worker

import (
	"context"
	"log"
	"time"

	"notification-service/internal/notification"
)

type Worker struct {
	service *notification.Service
}

func NewWorker(service *notification.Service) *Worker {
	return &Worker{
		service: service,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("Notification worker started")

	for {
		select {
		case <-ctx.Done():
			log.Println("Notification worker stopped")
			return

		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *Worker) process(ctx context.Context) {
	notifications, err := w.service.GetPending(ctx, 20)
	if err != nil {
		log.Printf("Failed to fetch notifications: %v", err)
		return
	}

	for _, n := range notifications {
		_, err := w.service.UpdateStatus(ctx, n.ID, "processing")
		if err != nil {
			log.Printf("Failed to update notification status: %v", err)
			continue
		}

		log.Printf("Processing notification: %s", n.Recipient)
	}
}
