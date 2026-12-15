package internal

import (
	"errors"
	"fmt"
	"log/slog"
)

type Worker struct {
	queue    *Queue
	registry *Registry
}

func NewWorker(queue *Queue, registry *Registry) (*Worker, error) {
	if queue == nil {
		return nil, errors.New("queue cannot be nil")
	}

	if registry == nil {
		return nil, errors.New("registry cannot be nil")
	}

	return &Worker{
		queue:    queue,
		registry: registry,
	}, nil
}

func (w *Worker) Run() {
	slog.Info("worker started")
	defer slog.Info("worker stopped")

	for !w.queue.isEmpty() {
		err := w.processNext()
		if err != nil {
			slog.Error("failed to process task", "error", err)
		}
	}
	slog.Debug("queue is empty")
}

func (w *Worker) processNext() error {
	task, err := w.queue.Dequeue()
	if err != nil {
		return fmt.Errorf("dequeuing task: %w", err)
	}
	logger := slog.With(
		"task_id", task.ID,
		"task_name", task.Name,
	)
	logger.Debug("task dequeued")

	handler, err := w.registry.Get(task.Name)
	if err != nil {
		return fmt.Errorf("task %s: getting handler %q: %w", task.ID, task.Name, err)
	}
	logger.Debug("handler found")

	err = handler(task.Payload)
	if err != nil {
		return fmt.Errorf("task %s: executing handler %q: %w", task.ID, task.Name, err)
	}
	logger.Debug("handler executed successfully")

	return nil
}
