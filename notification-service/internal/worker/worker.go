package worker

import (
	"context"
	"log"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"notification-service/internal/notification"
)

type Worker struct {
	service *notification.Service
	sender  notification.Sender
}

func NewWorker(
	service *notification.Service,
	sender notification.Sender,
) *Worker {
	return &Worker{
		service: service,
		sender:  sender,
	}
}

func calculateRetryDelay(attempts int32) time.Duration {
	seconds := math.Pow(2, float64(attempts-1)) * 10

	return time.Duration(seconds) * time.Second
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
	recovered, err := w.service.RecoverStuck(ctx)
	if err != nil {
		log.Printf("Failed to recover stuck notifications: %v", err)
	} else if len(recovered) > 0 {
		log.Printf("Recovered %d stuck notifications", len(recovered))
	}
	notifications, err := w.service.GetPending(ctx, 20)
	if err != nil {
		log.Printf("Failed to fetch notifications: %v", err)
		return
	}

	for _, n := range notifications {
		if _, err := w.service.UpdateStatus(ctx, n.ID, "processing"); err != nil {
			log.Printf("Failed to update notification status: %v", err)
			continue
		}

		updated, err := w.service.IncrementAttempts(ctx, n.ID)
		if err != nil {
			log.Printf("Failed to increment attempts: %v", err)
			continue
		}

		log.Printf("Processing notification: %s", n.Recipient)

		if err := w.sender.Send(ctx, n); err != nil {
			log.Printf("Failed to send notification: %v", err)

			if recordErr := w.service.RecordError(ctx, n.ID, err.Error()); recordErr != nil {
				log.Printf("Failed to record error: %v", recordErr)
			}

			if updated.Attempts < 3 {
				delay := calculateRetryDelay(updated.Attempts)
				nextRetry := time.Now().Add(delay)

				_, retryErr := w.service.ScheduleRetry(
					ctx,
					n.ID,
					pgtype.Timestamptz{
						Time:  nextRetry,
						Valid: true,
					},
				)

				if retryErr != nil {
					log.Printf("Failed to schedule retry: %v", retryErr)
				}
			} else {
				_, statusErr := w.service.UpdateStatus(ctx, n.ID, "failed")
				if statusErr != nil {
					log.Printf("Failed to mark notification as failed: %v", statusErr)
				}
			}

			continue
		}

		_, err = w.service.UpdateStatus(ctx, n.ID, "sent")
		if err != nil {
			log.Printf("Failed to mark notification as sent: %v", err)
		}
	}
}
