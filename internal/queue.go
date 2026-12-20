package internal

import (
	"context"
	"errors"
)

var (
	ErrQueueClosed         = errors.New("queue is closed")
	ErrCapacityNotPositive = errors.New("capacity must be a positive number")
)

type Queue struct {
	tasks chan *Task
}

func NewQueue(capacity int) (*Queue, error) {
	if capacity < 1 {
		return nil, ErrCapacityNotPositive
	}

	return &Queue{
		tasks: make(chan *Task, capacity),
	}, nil
}

func (q *Queue) Enqueue(ctx context.Context, task *Task) error {
	if err := task.Validate(); err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	select {
	case q.tasks <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func (q *Queue) Dequeue(ctx context.Context) (*Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	select {
	case task, ok := <-q.tasks:
		if !ok {
			return nil, ErrQueueClosed
		}
		return task, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func (q *Queue) Close() {
	close(q.tasks)
}
func (q *Queue) Len() int {
	return len(q.tasks)
}
func (q *Queue) Cap() int {
	return cap(q.tasks)
}

func (q *Queue) isEmpty() bool {
	return q.Len() == 0
}
