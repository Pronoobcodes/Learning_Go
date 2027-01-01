package notification

import (
	"context"
	"testing"
)

func TestCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		input CreateInput
	}{
		{
			name: "missing recipient",
			input: CreateInput{
				Channel: "email",
				Body:    "Hello",
			},
		},
		{
			name: "missing channel",
			input: CreateInput{
				Recipient: "test@example.com",
				Body:      "Hello",
			},
		},
		{
			name: "missing body",
			input: CreateInput{
				Recipient: "test@example.com",
				Channel:   "email",
			},
		},
		{
			name: "invalid channel",
			input: CreateInput{
				Recipient: "test@example.com",
				Channel:   "fax",
				Body:      "Hello",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &Service{}

			_, err := service.Create(context.Background(), tt.input)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestValidChannels(t *testing.T) {
	validChannels := []string{"email", "sms", "push"}

	for _, channel := range validChannels {
		t.Run(channel, func(t *testing.T) {
			if !isValidChannel(channel) {
				t.Errorf("expected %q to be a valid channel", channel)
			}
		})
	}
}
