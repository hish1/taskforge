package internal

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNewQueue(t *testing.T) {
	q, err := NewQueue(10)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Len() != 0 {
		t.Errorf("expected lengh 0, got %d", q.Len())
	}
	if q.Cap() != 10 {
		t.Errorf("expected capacity 10, got %d", q.Cap())
	}
}
func TestNewQueueNoCapacity(t *testing.T) {
	_, err := NewQueue(0)

	if !errors.Is(err, ErrCapacityNotPositive) {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestEnqueue(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	task := &Task{Name: "test"}
	err = q.Enqueue(ctx, task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 1 {
		t.Errorf("expected length 1, got %d", q.Len())
	}
}
func TestEnqueueCanceled(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	task := &Task{Name: "test"}
	err = q.Enqueue(ctx, task)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled error, got: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}
func TestEnqueueTimeout(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	ctx := context.Background()
	task := &Task{Name: "test"}
	err = q.Enqueue(ctx, task)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	err = q.Enqueue(ctx, task)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout error, got: %v", err)
	}

	if q.Len() != 1 {
		t.Errorf("expected length 1, got %d", q.Len())
	}
}
func TestEnqueueOverCapacity(t *testing.T) {
	q, err := NewQueue(1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	task := &Task{Name: "test"}
	task2 := &Task{Name: "test"}
	err = q.Enqueue(ctx, task)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- q.Enqueue(ctx, task2)
	}()

	select {
	case err := <-done:
		t.Fatalf("expected task to wait for chanel memory to get free spot, got: %v", err)
	case <-time.After(50 * time.Millisecond):
		//
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected task to wait for chanel memory to get free spot, got: %v", err)
		}
	case <-time.After(50 * time.Millisecond):
		t.Fatal("queue did not close")
	}
}
func TestEnqueueEmpty(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	task := &Task{}
	err = q.Enqueue(ctx, task)
	if !errors.Is(err, ErrTaskNameEmpty) {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}

func TestDequeue(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	task := &Task{Name: "send_email"}
	q.Enqueue(ctx, task)
	_, err = q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}
func TestDequeueCanceled(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	task := &Task{Name: "send_email"}
	ctx := context.Background()
	q.Enqueue(ctx, task)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = q.Dequeue(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 1 {
		t.Errorf("expected length 1, got %d", q.Len())
	}
}
func TestDequeueTimeout(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()
	_, err = q.Dequeue(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}
func TestDequeueClosedWithTasks(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	task := &Task{Name: "send_email"}
	q.Enqueue(ctx, task)
	q.Close()
	_, err = q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if q.Len() != 0 {
		t.Errorf("expected length 0, got %d", q.Len())
	}
}
func TestDequeueClosed(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	q.Close()
	_, err = q.Dequeue(ctx)
	if !errors.Is(err, ErrQueueClosed) {
		t.Fatalf("expected queue to be closed")
	}
}
func TestDequeueEmpty(t *testing.T) {
	q, err := NewQueue(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 2)
	go func() {
		_, err := q.Dequeue(ctx)
		done <- err
	}()

	select {
	case err := <-done:
		t.Fatalf("expected chanel to wait for task, got: %v", err)
	case <-time.After(50 * time.Millisecond):
		//
	}

	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected task to wait for new task, got: %v", err)
		}
	case <-time.After(50 * time.Millisecond):
		t.Fatal("queue did not close")
	}
}

func TestQueueFIFO(t *testing.T) {
	q, err := NewQueue(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	task1 := &Task{Name: "1"}
	task2 := &Task{Name: "2"}
	task3 := &Task{Name: "3"}

	q.Enqueue(ctx, task1)
	q.Enqueue(ctx, task2)
	q.Enqueue(ctx, task3)

	deletedTasks := [3]*Task{}
	deletedTasks[0], _ = q.Dequeue(ctx)
	deletedTasks[1], _ = q.Dequeue(ctx)
	deletedTasks[2], _ = q.Dequeue(ctx)

	expected := [3]*Task{task1, task2, task3}

	if deletedTasks != expected {
		t.Errorf("expected %v, got %v", expected, deletedTasks)
	}
}
