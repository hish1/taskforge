package internal

import "errors"

var ErrQueueEmpty = errors.New("queue is empty")

type Queue struct {
	tasks []*Task
}

func NewQueue() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(task *Task) error {
	if err := task.Validate(); err != nil {
		return err
	}

	q.tasks = append(q.tasks, task)
	return nil
}
func (q *Queue) Dequeue() (*Task, error) {
	if q.isEmpty() {
		return nil, ErrQueueEmpty
	}

	first := q.tasks[0]
	q.tasks[0] = nil
	q.tasks = q.tasks[1:]
	return first, nil
}
func (q *Queue) Len() int {
	return len(q.tasks)
}
func (q *Queue) isEmpty() bool {
	return q.Len() == 0
}
