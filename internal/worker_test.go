package internal

import (
	"errors"
	"slices"
	"testing"

	"github.com/hish1/taskforge/internal/handlers"
)

func setupRegistry(t *testing.T) *Registry {
	t.Helper()

	registry := NewRegistry()

	handlers := map[string]Handler{
		"print_message": handlers.PrintMessage,
		"calculate_sum": handlers.CalculateSum,
		"always_fail":   handlers.AlwaysFail,
	}

	for name, handler := range handlers {
		if err := registry.Register(name, handler); err != nil {
			t.Fatal(err)
		}
	}

	return registry
}

func setupWorker(t *testing.T) (*Worker, *Queue, *Registry) {
	t.Helper()

	queue := NewQueue()
	registry := setupRegistry(t)

	worker, err := NewWorker(queue, registry)
	if err != nil {
		t.Fatal(err)
	}

	return worker, queue, registry
}

func enqueueTask(
	t *testing.T,
	queue *Queue,
	name string,
	payload map[string]any,
) *Task {
	t.Helper()

	task, err := NewTask(name, payload)
	if err != nil {
		t.Fatal(err)
	}

	if err := queue.Enqueue(task); err != nil {
		t.Fatal(err)
	}

	return task
}

func TestNewWorker(t *testing.T) {
	worker, queue, registry := setupWorker(t)

	if worker == nil {
		t.Fatalf("expected worker to be initialized, got nil")
	}
	if worker.queue != queue {
		t.Errorf("expected queue to be initialized, got nil")
	}
	if worker.registry != registry {
		t.Errorf("expected registry to be initialized, got nil")
	}
}

func TestProcessNext(t *testing.T) {
	worker, queue, registry := setupWorker(t)

	called := 0
	handler := func(payload map[string]any) error {
		called += 1
		return nil
	}

	if err := registry.Register("test_counter", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTask(t, queue, "test_counter", nil)

	err := worker.processNext()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if called != 1 {
		t.Fatalf("expected handler to be procceded")
	}
	if !queue.isEmpty() {
		t.Errorf("expected queue to be empty after processing, but it's not")
	}
}

func TestProcessNextEmptyQueue(t *testing.T) {
	worker, _, _ := setupWorker(t)

	err := worker.processNext()
	if !errors.Is(err, ErrQueueEmpty) {
		t.Fatalf("expected queue empty error, got %v", err)
	}
}

func TestProcessNextUnknownHandler(t *testing.T) {
	worker, queue, _ := setupWorker(t)

	enqueueTask(t, queue, "unknown_handler", nil)

	err := worker.processNext()
	if !errors.Is(err, ErrHandlerNotFound) {
		t.Fatalf("expected handler not found error, got %v", err)
	}
	if !queue.isEmpty() {
		t.Errorf("expected queue to be empty after processing, but it's not")
	}
}

func TestProcessNextHandlerError(t *testing.T) {
	worker, queue, _ := setupWorker(t)

	enqueueTask(t, queue, "print_message", map[string]any{"message": 0})

	err := worker.processNext()
	if !errors.Is(err, handlers.ErrInvalidMessageType) {
		t.Fatalf("expected invalid message type error, got %v", err)
	}
	if !queue.isEmpty() {
		t.Errorf("expected queue to be empty after processing, but it's not")
	}
}

func TestRun(t *testing.T) {
	worker, queue, _ := setupWorker(t)

	enqueueTask(t, queue, "print_message", map[string]any{"message": "first message"})
	enqueueTask(t, queue, "print_message", map[string]any{"message": "second message"})

	worker.Run()

	if !queue.isEmpty() {
		t.Error("expected queue to be empty")
	}
}

func TestRunEmptyQueue(t *testing.T) {
	worker, _, _ := setupWorker(t)
	worker.Run()
}

func TestRunContinuousAfterError(t *testing.T) {
	worker, queue, registry := setupWorker(t)

	called := false

	handler := func(payload map[string]any) error {
		called = true
		return nil
	}

	if err := registry.Register("test_success", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTask(t, queue, "always_fail", nil)
	enqueueTask(t, queue, "test_success", nil)

	worker.Run()
	if !called {
		t.Errorf("expected worker to continue")
	}
}

func TestRunFIFO(t *testing.T) {
	worker, queue, registry := setupWorker(t)

	var called []string

	handler := func(payload map[string]any) error {
		called = append(called, payload["message"].(string))
		return nil
	}

	if err := registry.Register("test_order", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTask(t, queue, "test_order", map[string]any{"message": "first"})
	enqueueTask(t, queue, "test_order", map[string]any{"message": "second"})

	worker.Run()
	expected := []string{"first", "second"}
	if !slices.Equal(expected, called) {
		t.Errorf("expected %v, got %v", expected, called)
	}
}
