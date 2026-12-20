package internal

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrEmptyHandlerName = errors.New("handler name cannot be empty")
	ErrNilHandler       = errors.New("handler cannot be nil")
	ErrHandlerExists    = errors.New("handler already exists")
	ErrHandlerNotFound  = errors.New("handler not found")
)

type Handler func(ctx context.Context, payload map[string]any) error

type Registry struct {
	handlers map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{
		handlers: make(map[string]Handler),
	}
}

func (r *Registry) Register(name string, handler Handler) error {
	if strings.TrimSpace(name) == "" {
		return ErrEmptyHandlerName
	}
	if r.Exists(name) {
		return ErrHandlerExists
	}
	if handler == nil {
		return ErrNilHandler
	}
	r.handlers[name] = handler
	return nil
}

func (r *Registry) Get(name string) (Handler, error) {
	handler, ok := r.handlers[name]

	if !ok {
		return nil, ErrHandlerNotFound
	}
	return handler, nil
}

func (r *Registry) Exists(name string) bool {
	_, ok := r.handlers[name]
	return ok
}
