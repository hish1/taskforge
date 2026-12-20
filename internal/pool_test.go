package internal

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hish1/taskforge/internal/handlers"
)

func setupRegistryPoolTest(t *testing.T) *Registry {
	t.Helper()

	registry := NewRegistry()

	handlers := map[string]Handler{
		"print_message": handlers.PrintMessage,
		"calculate_sum": handlers.CalculateSum,
		"always_fail":   handlers.AlwaysFail,
		"sleep_task":    handlers.SleepTask,
	}

	for name, handler := range handlers {
		if err := registry.Register(name, handler); err != nil {
			t.Fatal(err)
		}
	}

	return registry
}

func setupForPoolTest(t *testing.T) (*Queue, *Registry) {
	queue, err := NewQueue(12)
	if err != nil {
		t.Fatal(err)
	}
	registry := setupRegistryPoolTest(t)
	return queue, registry
}

func enqueueTaskPoolTest(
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

func TestNewWorkerPool(t *testing.T) {
	queue, registry := setupForPoolTest(t)
	pool, err := NewWorkerPool(queue, registry, 3)
	if err != nil {
		t.Fatalf("failed to initialize worker pool, error: %v", err)
	}
	if len(pool.workers) != 3 {
		t.Fatalf("expected 3 workers to be initialized, got %d", len(pool.workers))
	}

	expected := []int{0, 1, 2}
	ids := make([]int, 0, 3)
	for _, w := range pool.workers {
		if w == nil {
			t.Fatalf("expected initialized worker, got nil")
		}
		ids = append(ids, w.id)
	}
	if !slices.Equal(expected, ids) {
		t.Errorf("expected worker ids to be %v, got %v", expected, ids)
	}
}
func TestNewWorkerPoolNoQueue(t *testing.T) {
	_, err := NewWorkerPool(nil, nil, 3)
	if !errors.Is(err, ErrQueueCantBeNil) {
		t.Fatalf("expected queue is nil error, got: %v", err)
	}
}
func TestNewWorkerPoolNoRegistry(t *testing.T) {
	_, err := NewWorkerPool(&Queue{}, nil, 3)
	if !errors.Is(err, ErrRegistryCantBeNil) {
		t.Fatalf("expected registry is nil error, got: %v", err)
	}
}

func TestNewWorkerPoolInvalidConcurency(t *testing.T) {
	queue, registry := setupForPoolTest(t)
	_, err := NewWorkerPool(queue, registry, -1)
	if !errors.Is(err, ErrConcurrencyNotPositive) {
		t.Fatalf("expected concurrensy not positive error, got: %v", err)
	}
}
func TestWorkerPoolProcessesAllTasks(t *testing.T) {
	queue, registry := setupForPoolTest(t)
	pool, err := NewWorkerPool(queue, registry, 3)
	if err != nil {
		t.Fatalf("failed to initialize worker pool, error: %v", err)
	}

	var called atomic.Int64
	handler := func(ctx context.Context, payload map[string]any) error {
		called.Add(1)
		return nil
	}
	if err := registry.Register("counter", handler); err != nil {
		t.Fatal("failed to register new handler")
	}

	enqueueTaskPoolTest(t, queue, "counter", nil)
	enqueueTaskPoolTest(t, queue, "counter", nil)
	enqueueTaskPoolTest(t, queue, "counter", nil)
	queue.Close()

	ctx := context.Background()
	pool.Start(ctx)
	pool.Wait()

	if queue.Len() != 0 {
		t.Fatalf("expected queue to be empty")
	}
	if called.Load() != 3 {
		t.Errorf("expected all tasks to be procceded, got %d", called.Load())
	}
}
func TestWorkerPoolConcurrency(t *testing.T) {
	queue, registry := setupForPoolTest(t)
	pool, err := NewWorkerPool(queue, registry, 3)
	if err != nil {
		t.Fatalf("failed to initialize worker pool, error: %v", err)
	}

	started := make(chan struct{}, 3)
	release := make(chan struct{})
	handler := func(ctx context.Context, payload map[string]any) error {
		started <- struct{}{}
		<-release
		return nil
	}
	if err := registry.Register("concurrency", handler); err != nil {
		t.Fatal("failed to register new handler")
	}

	enqueueTaskPoolTest(t, queue, "concurrency", nil)
	enqueueTaskPoolTest(t, queue, "concurrency", nil)
	enqueueTaskPoolTest(t, queue, "concurrency", nil)
	queue.Close()

	ctx := context.Background()
	pool.Start(ctx)
	defer pool.Wait()
	defer close(release)

	timeout := time.After(time.Second)
	for i := range 3 {

		select {
		case <-timeout:
			t.Fatalf("expected 3 tasks to execute concurrently, got %d", i)
		case <-started:
			//
		}
	}
}
func TestWorkerPoolCanceled(t *testing.T) {
	queue, registry := setupForPoolTest(t)
	pool, err := NewWorkerPool(queue, registry, 3)
	if err != nil {
		t.Fatalf("failed to initialize worker pool, error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool.Start(ctx)

	done := make(chan struct{})
	go func() {
		pool.Wait()
		close(done)
	}()

	cancel()
	select {
	case <-time.After(time.Second):
		t.Fatal("worker pool did not stop")
	case <-done:
		//
	}
}
