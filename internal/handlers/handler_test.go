package handlers

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPrintMessage(t *testing.T) {
	payload := map[string]any{"message": "test message"}
	ctx := context.Background()

	if err := PrintMessage(ctx, payload); err != nil {
		t.Errorf("PrintMessage failed: %v", err)
	}
}
func TestPrintMessageCanceled(t *testing.T) {
	payload := map[string]any{"message": "test message"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := PrintMessage(ctx, payload); !errors.Is(err, context.Canceled) {
		t.Errorf("expected handler to be canceled, got: %v", err)
	}
}
func TestPrintMessageNotString(t *testing.T) {
	payload := map[string]any{"message": 0}
	ctx := context.Background()

	if err := PrintMessage(ctx, payload); !errors.Is(err, ErrInvalidMessageType) {
		t.Errorf("expected ErrInvalidMessageType, got: %v", err)
	}
}
func TestPrintMessageNoKey(t *testing.T) {
	payload := map[string]any{"": "test message"}
	ctx := context.Background()

	if err := PrintMessage(ctx, payload); !errors.Is(err, ErrMessageNotFound) {
		t.Errorf("expected ErrMessageNotFound, got: %v", err)
	}
}
func TestPrintMessageNoPayload(t *testing.T) {
	ctx := context.Background()
	if err := PrintMessage(ctx, nil); !errors.Is(err, ErrPayloadNotFound) {
		t.Errorf("expected ErrPayloadNotFound, got: %v", err)
	}
}

func TestCalculateSum(t *testing.T) {
	payload := map[string]any{"a": 5, "b": 10}
	sum, err := calculate(payload)
	if err != nil {
		t.Fatalf("CalculateSum failed: %v", err)
	}
	if sum != 15 {
		t.Errorf("CalculateSum returned incorrect sum: got %d, want %d", sum, 15)
	}
}
func TestCalculateSumNegatives(t *testing.T) {
	payload := map[string]any{"a": -5, "b": -10}
	sum, err := calculate(payload)
	if err != nil {
		t.Fatalf("CalculateSum failed: %v", err)
	}
	if sum != -15 {
		t.Errorf("CalculateSum returned incorrect sum: got %d, want %d", sum, -15)
	}
}
func TestCalculateSumString(t *testing.T) {
	payload := map[string]any{"a": "5", "b": 10}
	_, err := calculate(payload)
	if !errors.Is(err, ErrInvalidSumType) {
		t.Fatalf("expected ErrInvalidSumType, got: %v", err)
	}
}
func TestCalculateSumDecimal(t *testing.T) {
	payload := map[string]any{"a": 5.5, "b": 10.5}
	_, err := calculate(payload)
	if !errors.Is(err, ErrInvalidSumType) {
		t.Fatalf("expected ErrInvalidSumType, got: %v", err)
	}
}
func TestCalculateSumNoPayload(t *testing.T) {
	_, err := calculate(nil)
	if !errors.Is(err, ErrPayloadNotFound) {
		t.Fatalf("expected ErrPayloadNotFound, got: %v", err)
	}
}
func TestCalculateSumHandler(t *testing.T) {
	payload := map[string]any{"a": 5, "b": 10}
	ctx := context.Background()

	if err := CalculateSum(ctx, payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestCalculateSumHandlerCanceled(t *testing.T) {
	payload := map[string]any{"a": 5, "b": 10}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := CalculateSum(ctx, payload); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected handler to be canceled, got: %v", err)
	}
}

func TestAlwaysFail(t *testing.T) {
	ctx := context.Background()
	if err := AlwaysFail(ctx, nil); err == nil {
		t.Errorf("AlwaysFail did not return an error")
	}
}
func TestAlwaysFailCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := AlwaysFail(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("expected handler to be canceled, got: %v", err)
	}
}

func TestSleepTask(t *testing.T) {
	ctx := context.Background()

	if err := SleepTask(ctx, map[string]any{"seconds": 5}); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
func TestSleepTaskCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := SleepTask(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("expected handler to be canceled, got: %v", err)
	}
}
func TestSleepTaskTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	if err := SleepTask(ctx, map[string]any{"seconds": 5}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected handler to be canceled, got: %v", err)
	}
}
