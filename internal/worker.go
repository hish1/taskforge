package internal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

var (
	ErrQueueCantBeNil    = errors.New("queue cant be nil")
	ErrRegistryCantBeNil = errors.New("registry cant be nil")
)

type Worker struct {
	id       int
	queue    *Queue
	registry *Registry
}

func NewWorker(id int, queue *Queue, registry *Registry) (*Worker, error) {
	if queue == nil {
		return nil, ErrQueueCantBeNil
	}

	if registry == nil {
		return nil, ErrRegistryCantBeNil
	}

	return &Worker{
		id:       id,
		queue:    queue,
		registry: registry,
	}, nil
}

func (w *Worker) Run(ctx context.Context) error {
	logger := slog.With("worker_id", w.id)
	logger.Info("worker started")
	defer logger.Info("worker stopped")

	for {
		task, err := w.queue.Dequeue(ctx)
		if errors.Is(err, ErrQueueClosed) {
			logger.Info("queue is closed")
			return nil
		} else if err != nil {
			return fmt.Errorf("error while dequeuing task: %w", err)
		}

		err = w.processNext(ctx, task)
		if err != nil {
			logger.Error(
				"error while processing task",
				"task_id", task.ID,
				"error", err,
			)
		}

		if err := ctx.Err(); err != nil {
			return err
		}
	}
}

func (w *Worker) processNext(ctx context.Context, task *Task) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	logger := slog.With(
		"worker_id", w.id,
		"task_id", task.ID,
		"task_name", task.Name,
	)

	handler, err := w.registry.Get(task.Name)
	if err != nil {
		return fmt.Errorf("worker %d, task %s: getting handler %q: %w", w.id, task.ID, task.Name, err)
	}
	logger.Debug("handler found")

	err = handler(ctx, task.Payload)
	if err != nil {
		return fmt.Errorf("worker %d, task %s: executing handler %q: %w", w.id, task.ID, task.Name, err)
	}
	logger.Debug("handler executed successfully")

	return nil
}
