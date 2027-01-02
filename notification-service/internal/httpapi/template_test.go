package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"notification-service/internal/notification"
)

func TestCreateAndRenderTemplate(t *testing.T) {
	t.Skip("requires PostgreSQL template store")
	service := notification.NewService(nil, nil)
	handler := NewNotificationHandler(service)
	router := NewRouter(handler)

	createBody := `{
		"name": "welcome",
		"subject": "Welcome {{.name}}",
		"body": "Hello {{.name}}, welcome to {{.platform}}!"
	}`

	createReq := httptest.NewRequest(
		http.MethodPost,
		"/templates",
		bytes.NewBufferString(createBody),
	)

	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d",
			http.StatusCreated, createRec.Code)
	}

	renderBody := `{
		"data": {
			"name": "John",
			"platform": "MyApp"
		}
	}`

	renderReq := httptest.NewRequest(
		http.MethodPost,
		"/templates/welcome/render",
		bytes.NewBufferString(renderBody),
	)

	renderRec := httptest.NewRecorder()
	router.ServeHTTP(renderRec, renderReq)

	if renderRec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d",
			http.StatusOK, renderRec.Code)
	}

	var got struct {
		Subject string `json:"subject"`
		Body    string `json:"body"`
	}

	if err := json.NewDecoder(renderRec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.Subject != "Welcome John" {
		t.Errorf("unexpected subject: %s", got.Subject)
	}

	if got.Body != "Hello John, welcome to MyApp!" {
		t.Errorf("unexpected body: %s", got.Body)
	}
}

func TestRenderTemplateNotFound(t *testing.T) {
	t.Skip("requires PostgreSQL template store")
	service := notification.NewService(nil, nil)
	handler := NewNotificationHandler(service)
	router := NewRouter(handler)

	req := httptest.NewRequest(
		http.MethodPost,
		"/templates/missing/render",
		bytes.NewBufferString(`{"data":{}}`),
	)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d",
			http.StatusNotFound, rec.Code)
	}
}