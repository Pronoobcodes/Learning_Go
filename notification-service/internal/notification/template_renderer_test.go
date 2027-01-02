package notification

import (
	"errors"
	"testing"
)

func TestRenderTemplate(t *testing.T) {
	tmpl := Template{
		Name:    "welcome",
		Subject: "Welcome {{.name}}",
		Body:    "Hello {{.name}}, welcome to {{.platform}}!",
	}

	data := map[string]string{
		"name":     "John",
		"platform": "MyApp",
	}

	subject, body, err := RenderTemplate(tmpl, data)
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

func TestRenderTemplateMissingVariable(t *testing.T) {
	tmpl := Template{
		Name:    "welcome",
		Subject: "Welcome {{.name}}",
		Body:    "Hello {{.name}}, welcome to {{.platform}}!",
	}

	data := map[string]string{
		"name": "John",
	}

	_, _, err := RenderTemplate(tmpl, data)

	if err == nil {
		t.Fatal("expected an error for missing template variable")
	}
}

func TestTemplateStore(t *testing.T) {
	store := NewTemplateStore()

	tmpl := Template{
		Name:    "welcome",
		Subject: "Welcome {{.name}}",
		Body:    "Hello {{.name}}!",
	}

	store.Save(tmpl)

	retrieved, err := store.Get("welcome")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if retrieved.Name != tmpl.Name {
		t.Errorf("expected name %q, got %q", tmpl.Name, retrieved.Name)
	}

	if retrieved.Subject != tmpl.Subject {
		t.Errorf("unexpected subject: %s", retrieved.Subject)
	}
}

func TestTemplateStoreNotFound(t *testing.T) {
	store := NewTemplateStore()

	_, err := store.Get("does-not-exist")

	if !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
}

func TestTemplateStoreRejectsEmptyName(t *testing.T) {
    store := NewTemplateStore()

    err := store.Save(Template{
        Subject: "Welcome",
        Body:    "Hello!",
    })

    if !errors.Is(err, ErrInvalidTemplateName) {
        t.Fatalf("expected ErrInvalidTemplateName, got %v", err)
    }
}

func TestTemplateStoreRejectsWhitespaceName(t *testing.T) {
    store := NewTemplateStore()

    err := store.Save(Template{
        Name: "   ",
        Body: "Hello!",
    })

    if !errors.Is(err, ErrInvalidTemplateName) {
        t.Fatalf("expected ErrInvalidTemplateName, got %v", err)
    }
}