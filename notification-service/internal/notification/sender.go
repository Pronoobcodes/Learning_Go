package notification

import (
	"context"
	"log"

	"notification-service/internal/store/db"
)

type Sender interface {
	Send(ctx context.Context, n db.Notification) error
}

type LogSender struct{}

func NewLogSender() *LogSender {
	return &LogSender{}
}

func (s *LogSender) Send(ctx context.Context, n db.Notification) error {
	log.Printf(
		"Sending notification to %s via %s",
		n.Recipient,
		n.Channel,
	)

	return nil
}
