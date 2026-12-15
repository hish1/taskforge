package handlers

import (
	"errors"
	"testing"
)

func TestPrintMessage(t *testing.T) {
	payload := map[string]any{"message": "test message"}

	if err := PrintMessage(payload); err != nil {
		t.Errorf("PrintMessage failed: %v", err)
	}
}

func TestPrintMessageNotString(t *testing.T) {
	payload := map[string]any{"message": 0}

	if err := PrintMessage(payload); !errors.Is(err, ErrInvalidMessageType) {
		t.Errorf("expected ErrInvalidMessageType, got: %v", err)
	}
}

func TestPrintMessageNoKey(t *testing.T) {
	payload := map[string]any{"": "test message"}

	if err := PrintMessage(payload); !errors.Is(err, ErrMessageNotFound) {
		t.Errorf("expected ErrMessageNotFound, got: %v", err)
	}
}

func TestPrintMessageNoPayload(t *testing.T) {
	if err := PrintMessage(nil); !errors.Is(err, ErrPayloadNotFound) {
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

	if err := CalculateSum(payload); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAlwaysFail(t *testing.T) {
	if err := AlwaysFail(nil); err == nil {
		t.Errorf("AlwaysFail did not return an error")
	}
}
