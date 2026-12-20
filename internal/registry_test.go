package internal

import (
	"context"
	"errors"
	"testing"
)

func TestNewRegistry(t *testing.T) {
	r := NewRegistry()

	if r == nil {
		t.Fatalf("expected handlers map to be initialized, got nil")
	}
	if r.handlers == nil {
		t.Errorf("expected handlers map to be initialized, got nil")
	}
}

func TestNewRegister(t *testing.T) {
	r := NewRegistry()

	payload := func(ctx context.Context, payload map[string]any) error {
		return nil
	}

	err := r.Register("test", payload)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !r.Exists("test") {
		t.Errorf("expected handler to be registered, but it was not")
	}
}

func TestRegisterNameEmpty(t *testing.T) {
	r := NewRegistry()

	payload := func(ctx context.Context, payload map[string]any) error {
		return nil
	}

	err := r.Register("", payload)

	if !errors.Is(err, ErrEmptyHandlerName) {
		t.Errorf("expected: %v, got: %v", ErrEmptyHandlerName, err)
	}
}

func TestRegisterHandlerEmpty(t *testing.T) {
	r := NewRegistry()

	err := r.Register("test", nil)

	if !errors.Is(err, ErrNilHandler) {
		t.Errorf("expected: %v, got: %v", ErrNilHandler, err)
	}
}

func TestRegisterNameExists(t *testing.T) {
	r := NewRegistry()

	first := func(ctx context.Context, payload map[string]any) error {
		return nil
	}

	if err := r.Register("test", first); err != nil {
		t.Fatal(err)
	}
	second := func(ctx context.Context, payload map[string]any) error {
		return errors.New("second handler")
	}
	err := r.Register("test", second)

	if !errors.Is(err, ErrHandlerExists) {
		t.Errorf("expected: %v, got: %v", ErrHandlerExists, err)
	}
}

func TestGetHandler(t *testing.T) {
	r := NewRegistry()

	called := false
	payload := func(ctx context.Context, payload map[string]any) error {
		called = true
		return nil
	}
	if err := r.Register("test", payload); err != nil {
		t.Fatal(err)
	}
	handler, err := r.Get("test")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if handler == nil {
		t.Fatalf("expected handler to be returned, got nil")
	}

	if err = handler(nil, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Errorf("expected handler to be called, but it was not")
	}
}

func TestGetHandlerNotExists(t *testing.T) {
	r := NewRegistry()
	handler, err := r.Get("not_exists")

	if !errors.Is(err, ErrHandlerNotFound) {
		t.Errorf("expected: %v, got: %v", ErrHandlerNotFound, err)
	}
	if handler != nil {
		t.Errorf("expected nil handler, got %v", handler)
	}
}

func TestExistsHandler(t *testing.T) {
	r := NewRegistry()

	payload := func(ctx context.Context, payload map[string]any) error {
		return nil
	}
	if err := r.Register("test", payload); err != nil {
		t.Fatal(err)
	}

	exists := r.Exists("test")
	if !exists {
		t.Errorf("expected handler to exist, got false")
	}
}

func TestExistsHandlerNotExists(t *testing.T) {
	r := NewRegistry()

	exists := r.Exists("not_exists")
	if exists {
		t.Fatalf("expected handler to not exist, got true")
	}
}
