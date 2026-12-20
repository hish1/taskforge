package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/hish1/taskforge/internal"
	"github.com/hish1/taskforge/internal/handlers"
)

func setupRegistry() (*internal.Registry, error) {
	registry := internal.NewRegistry()

	handlers := map[string]internal.Handler{
		"print_message": handlers.PrintMessage,
		"calculate_sum": handlers.CalculateSum,
		"always_fail":   handlers.AlwaysFail,
		"sleep_task":    handlers.SleepTask,
	}

	for name, handler := range handlers {
		if err := registry.Register(name, handler); err != nil {
			return nil, fmt.Errorf("failed to register handler %s", name)
		}
	}

	return registry, nil
}
func setupQueue(capacity int) (*internal.Queue, error) {
	queue, err := internal.NewQueue(capacity)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize queue: %w", err)
	}

	return queue, nil
}
func enqueueTask(
	ctx context.Context,
	queue *internal.Queue,
	name string,
	payload map[string]any,
) error {

	task, err := internal.NewTask(name, payload)
	if err != nil {
		return fmt.Errorf("failed to create new task %s", name)
	}

	if err := queue.Enqueue(ctx, task); err != nil {
		return fmt.Errorf("failed to enqueue new task %s", name)
	}

	return nil
}

func run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	registry, err := setupRegistry()
	if err != nil {
		return err
	}
	queue, err := setupQueue(10)
	if err != nil {
		return err
	}

	tasks := []struct {
		name    string
		payload map[string]any
	}{
		{"always_fail", nil},
		{"print_message", map[string]any{"message": "first message"}},
		{"calculate_sum", map[string]any{"a": 10, "b": 20}},
		{"unknown_handler", nil},
		{"print_message", map[string]any{"message": "finished"}},
	}
	for _, task := range tasks {
		if err = enqueueTask(ctx, queue, task.name, task.payload); err != nil {
			return err
		}
	}

	pool, err := internal.NewWorkerPool(queue, registry, 3)
	if err != nil {
		return err
	}
	pool.Start(ctx)
	defer func() {
		queue.Close()
		pool.Wait()
	}()

	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}
