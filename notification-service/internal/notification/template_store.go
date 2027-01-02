package notification

import (
    "errors"
    "strings"
    "sync"
)

var ErrTemplateNotFound = errors.New("template not found")

type TemplateStore struct {
    mu        sync.RWMutex
    templates map[string]Template
}

func NewTemplateStore() *TemplateStore {
    return &TemplateStore{
        templates: make(map[string]Template),
    }
}

var ErrInvalidTemplateName = errors.New("template name is required")

func (s *TemplateStore) Save(t Template) error {
    if strings.TrimSpace(t.Name) == "" {
        return ErrInvalidTemplateName
    }

    s.mu.Lock()
    defer s.mu.Unlock()

    s.templates[t.Name] = t

    return nil
}

func (s *TemplateStore) Get(name string) (Template, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    t, exists := s.templates[name]
    if !exists {
        return Template{}, ErrTemplateNotFound
    }

    return t, nil
}