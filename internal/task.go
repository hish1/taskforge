package internal

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTaskNameEmpty = errors.New("task name cannot be empty")
	ErrTaskNil       = errors.New("task cannot be nil")
)

type Task struct {
	ID        uuid.UUID
	Name      string
	Payload   map[string]any
	CreatedAt time.Time
}

func NewTask(name string, payload map[string]any) (*Task, error) {
	task := &Task{
		ID:        uuid.New(),
		Name:      name,
		Payload:   payload,
		CreatedAt: time.Now(),
	}

	if err := task.Validate(); err != nil {
		return nil, err
	}

	return task, nil
}

func (t *Task) Validate() error {
	if t == nil {
		return ErrTaskNil
	}
	if strings.TrimSpace(t.Name) == "" {
		return ErrTaskNameEmpty
	}

	return nil
}
