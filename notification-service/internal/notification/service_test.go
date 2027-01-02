package notification

import (
	"context"
	"errors"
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

func TestServiceRenderNotification(t *testing.T) {
	t.Skip("requires PostgreSQL template store")
	service := &Service{}

	service.SaveTemplate(context.Background(), Template{
		Name:    "welcome",
		Subject: "Welcome {{.name}}",
		Body:    "Hello {{.name}}, welcome to {{.platform}}!",
	})

	subject, body, err := service.RenderNotification(
		context.Background(),
		"welcome",
		map[string]string{
			"name":     "John",
			"platform": "MyApp",
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if subject != "Welcome John" {
		t.Errorf("unexpected subject: %s", subject)
	}

	if body != "Hello John, welcome to MyApp!" {
		t.Errorf("unexpected body: %s", body)
	}
}

func TestServiceRenderNotificationNotFound(t *testing.T) {
	t.Skip("requires PostgreSQL template store")
	service := &Service{}

	_, _, err := service.RenderNotification(
		context.Background(),
		"does-not-exist",
		map[string]string{},
	)

	if !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
}
