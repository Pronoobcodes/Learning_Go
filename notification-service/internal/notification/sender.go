package notification

import (
	"context"
	"errors"
	"log"

	"notification-service/internal/store/db"
)

type Sender interface {
	Send(ctx context.Context, n db.Notification) error
}

type LogSender struct {
	ShouldFail bool
}

func NewLogSender() *LogSender {
	return &LogSender{}
}

func (s *LogSender) Send(ctx context.Context, n db.Notification) error {
	if s.ShouldFail {
		return errors.New("simulated delivery failure")
	}

	log.Printf(
		"Sending notification to %s via %s",
		n.Recipient,
		n.Channel,
	)

	return nil
}
