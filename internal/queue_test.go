package internal

import (
	"errors"
	"testing"
)

func TestNewQueue(t *testing.T) {
	q := NewQueue()

	if q.Len() != 0 {
		t.Errorf("expected lengh 0, got %d", q.Len())
	}
}

func TestEnqueue(t *testing.T) {
	q := NewQueue()
	task := &Task{Name: "send_email"}

	err := q.Enqueue(task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 1 {
		t.Errorf("expected length 1, got %d", q.Len())
	}
}

func TestDequeue(t *testing.T) {
	q := NewQueue()
	task := &Task{Name: "send_email"}

	q.Enqueue(task)
	_, err := q.Dequeue()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}

func TestEnqueueEmpty(t *testing.T) {
	q := NewQueue()
	task := &Task{}

	err := q.Enqueue(task)
	if !errors.Is(err, ErrTaskNameEmpty) {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}

func TestDequeueEmpty(t *testing.T) {
	q := NewQueue()

	_, err := q.Dequeue()
	if !errors.Is(err, ErrQueueEmpty) {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}

func TestQueueFIFO(t *testing.T) {
	q := NewQueue()

	task1 := &Task{Name: "1"}
	task2 := &Task{Name: "2"}
	task3 := &Task{Name: "3"}

	q.Enqueue(task1)
	q.Enqueue(task2)
	q.Enqueue(task3)

	deletedTasks := [3]*Task{}
	deletedTasks[0], _ = q.Dequeue()
	deletedTasks[1], _ = q.Dequeue()
	deletedTasks[2], _ = q.Dequeue()

	expected := [3]*Task{task1, task2, task3}

	if deletedTasks != expected {
		t.Errorf("expected %v, got %v", expected, deletedTasks)
	}
}
