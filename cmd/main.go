package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"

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
			return nil, fmt.Errorf("failed to register handler %s, error: %w", name, err)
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
		return fmt.Errorf("failed to create new task %s, error: %w", name, err)
	}

	if err := queue.Enqueue(ctx, task); err != nil {
		return fmt.Errorf("failed to enqueue new task %s, error: %w", name, err)
	}

	return nil
}

func run() error {
	producerCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	workerCtx, cancelWorkers := context.WithCancel(
		context.Background(),
	)
	defer cancelWorkers()

	registry, err := setupRegistry()
	if err != nil {
		return err
	}
	queue, err := setupQueue(10)
	if err != nil {
		return err
	}

	pool, err := internal.NewWorkerPool(queue, registry, 3)
	if err != nil {
		return err
	}
	pool.Start(workerCtx)
	defer func() {
		queue.Close()
		pool.Wait()
	}()

	for i := range 20 {
		err = enqueueTask(producerCtx, queue, "sleep_task", map[string]any{"seconds": 2})

		if errors.Is(err, context.Canceled) {
			slog.Info("shutdown requested")
			return nil
		}
		if err != nil {
			return err
		}

		slog.Info("task enqueued", "task_id", i)
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}
