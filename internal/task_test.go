package internal

import (
	"errors"
	"testing"
)

func TestNewTask(t *testing.T) {
	_, err := NewTask("test", nil)
	if err != nil {
		t.Errorf("expected task to be initialized, got: %v", err)
	}
}
func TestValidate(t *testing.T) {
	task, err := NewTask("test", nil)
	if err != nil {
		t.Errorf("expected task to be initialized, got: %v", err)
	}

	if err := task.Validate(); err != nil {
		t.Errorf("expected validation to be succeeded, got: %v", err)
	}
}
func TestValidateNoTaskName(t *testing.T) {
	_, err := NewTask("", nil)
	if !errors.Is(err, ErrTaskNameEmpty) {
		t.Errorf("expected task to be initialized, got: %v", err)
	}
}
