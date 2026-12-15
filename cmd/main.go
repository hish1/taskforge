package main

import (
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
	}

	for name, handler := range handlers {
		if err := registry.Register(name, handler); err != nil {
			return nil, fmt.Errorf("failed to register handler %s", name)
		}
	}

	return registry, nil
}

func setupWorker() (*internal.Worker, *internal.Queue, error) {

	queue := internal.NewQueue()
	registry, err := setupRegistry()
	if err != nil {
		return nil, nil, err
	}

	worker, err := internal.NewWorker(queue, registry)
	if err != nil {
		return nil, nil, err
	}

	return worker, queue, nil
}

func enqueueTask(
	queue *internal.Queue,
	name string,
	payload map[string]any,
) error {

	task, err := internal.NewTask(name, payload)
	if err != nil {
		return fmt.Errorf("failed to create new task %s", name)
	}

	if err := queue.Enqueue(task); err != nil {
		return fmt.Errorf("failed to enqueue new task %s", name)
	}

	return nil
}

func run() error {
	worker, queue, err := setupWorker()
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
		if err = enqueueTask(queue, task.name, task.payload); err != nil {
			return err
		}
	}

	worker.Run()

	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}
