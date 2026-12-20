package internal

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/hish1/taskforge/internal/handlers"
)

func setupRegistryWorkerTest(t *testing.T) *Registry {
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

func setupWorkerWorkerTest(t *testing.T) (*Worker, *Queue, *Registry) {
	t.Helper()

	queue, err := NewQueue(10)
	registry := setupRegistryWorkerTest(t)

	worker, err := NewWorker(1, queue, registry)
	if err != nil {
		t.Fatal(err)
	}

	return worker, queue, registry
}

func enqueueTaskWorkerTest(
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

	ctx := context.Background()
	if err := queue.Enqueue(ctx, task); err != nil {
		t.Fatal(err)
	}

	return task
}

func TestNewWorker(t *testing.T) {
	worker, queue, registry := setupWorkerWorkerTest(t)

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
func TestNewWorkerNoQueue(t *testing.T) {
	_, err := NewWorker(1, nil, nil)

	if !errors.Is(err, ErrQueueCantBeNil) {
		t.Errorf("expected queue is nil error")
	}
}
func TestNewWorkerNoRegistry(t *testing.T) {
	queue, err := NewQueue(1)
	if err != nil {
		t.Fatalf("enxpected error: %s", err)
	}
	_, err = NewWorker(1, queue, nil)

	if !errors.Is(err, ErrRegistryCantBeNil) {
		t.Errorf("expected registry is nil error")
	}
}

func TestProcessNext(t *testing.T) {
	worker, queue, registry := setupWorkerWorkerTest(t)

	called := 0
	handler := func(ctx context.Context, payload map[string]any) error {
		called += 1
		return nil
	}

	if err := registry.Register("test_counter", handler); err != nil {
		t.Fatal(err)
	}

	task := enqueueTaskWorkerTest(t, queue, "test_counter", nil)
	ctx := context.Background()

	err := worker.processNext(ctx, task)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if called != 1 {
		t.Fatalf("expected handler to be procceded")
	}
}
func TestProcessNextUnknownHandler(t *testing.T) {
	worker, queue, _ := setupWorkerWorkerTest(t)

	task := enqueueTaskWorkerTest(t, queue, "unknown_handler", nil)
	ctx := context.Background()

	err := worker.processNext(ctx, task)
	if !errors.Is(err, ErrHandlerNotFound) {
		t.Fatalf("expected handler not found error, got %v", err)
	}
}
func TestProcessNextHandlerError(t *testing.T) {
	worker, queue, _ := setupWorkerWorkerTest(t)

	task := enqueueTaskWorkerTest(t, queue, "print_message", map[string]any{"message": 0})
	ctx := context.Background()

	err := worker.processNext(ctx, task)
	if !errors.Is(err, handlers.ErrInvalidMessageType) {
		t.Fatalf("expected invalid message type error, got %v", err)
	}
}

func TestRunEmptyQueueWaitsTask(t *testing.T) {
	worker, _, _ := setupWorkerWorkerTest(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- worker.Run(ctx)
	}()

	select {
	case err := <-done:
		t.Errorf("expected run to wait for a task, got: %v", err)
	case <-time.After(50 * time.Millisecond):
		//
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected worker to be canceled, got: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func TestRunEndsAfterQueueClosed(t *testing.T) {
	worker, _, _ := setupWorkerWorkerTest(t)
	ctx := context.Background()

	worker.queue.Close()
	err := worker.Run(ctx)

	if err != nil {
		t.Errorf("expected worker to stop after queue is closed and empty, got: %v", err)
	}
}
func TestRunContinuousAfterError(t *testing.T) {
	worker, queue, registry := setupWorkerWorkerTest(t)
	ctx := context.Background()

	called := false
	handler := func(ctx context.Context, payload map[string]any) error {
		called = true
		return nil
	}

	if err := registry.Register("test_success", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTaskWorkerTest(t, queue, "always_fail", nil)
	enqueueTaskWorkerTest(t, queue, "test_success", nil)

	queue.Close()
	worker.Run(ctx)
	if !called {
		t.Errorf("expected worker to continue")
	}
}
func TestRunFIFO(t *testing.T) {
	worker, queue, registry := setupWorkerWorkerTest(t)
	ctx := context.Background()

	var called []string
	handler := func(ctx context.Context, payload map[string]any) error {
		called = append(called, payload["message"].(string))
		return nil
	}

	if err := registry.Register("test_order", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTaskWorkerTest(t, queue, "test_order", map[string]any{"message": "first"})
	enqueueTaskWorkerTest(t, queue, "test_order", map[string]any{"message": "second"})

	queue.Close()
	worker.Run(ctx)
	expected := []string{"first", "second"}
	if !slices.Equal(expected, called) {
		t.Errorf("expected %v, got %v", expected, called)
	}
}
func TestRunCancel(t *testing.T) {
	worker, _, _ := setupWorkerWorkerTest(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := worker.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("expected worker to be canceled, got: %v", err)
	}
}
func TestRunCanceledWhileProcessing(t *testing.T) {
	worker, queue, registry := setupWorkerWorkerTest(t)
	ctx := context.Background()

	started := make(chan struct{})
	done := make(chan error, 1)
	handler := func(ctx context.Context, payload map[string]any) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	if err := registry.Register("cancel_test", handler); err != nil {
		t.Fatal(err)
	}

	enqueueTaskWorkerTest(t, queue, "cancel_test", nil)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		done <- worker.Run(ctx)
	}()

	select {
	case <-time.After(time.Second):
		t.Fatalf("handler did not start")
	case <-started:
		//
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected worker to timeout, got: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}
func TestRunTimeout(t *testing.T) {
	worker, _, _ := setupWorkerWorkerTest(t)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	worker.Run(ctx)
	if err := worker.Run(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected worker to timeout")
	}
}
