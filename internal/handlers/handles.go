package handlers

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrPayloadNotFound    = errors.New("payload is nil")
	ErrMessageNotFound    = errors.New("message key not found")
	ErrInvalidMessageType = errors.New("message must be a string")
	ErrInvalidSumType     = errors.New("all values must be integers")
	ErrNoSecondsHanded    = errors.New("seconds were not handed")
	ErrInvalidSecondsType = errors.New("seconds must be integers")
	ErrSecondsNotPositive = errors.New("seconds must positive number")
)

func PrintMessage(ctx context.Context, payload map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if payload == nil {
		return ErrPayloadNotFound
	}

	value, exists := payload["message"]
	if !exists {
		return ErrMessageNotFound
	}

	message, ok := value.(string)
	if !ok {
		return ErrInvalidMessageType
	}

	fmt.Println(message)
	return nil
}

func calculate(payload map[string]any) (int, error) {
	if payload == nil {
		return 0, ErrPayloadNotFound
	}
	sum := 0
	for _, value := range payload {
		if v, ok := value.(int); ok {
			sum += v
		} else {
			return 0, ErrInvalidSumType
		}
	}
	return sum, nil
}

func CalculateSum(ctx context.Context, payload map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if payload == nil {
		return ErrPayloadNotFound
	}
	sum, err := calculate(payload)
	if err != nil {
		return err
	}
	fmt.Println(sum)
	return nil
}

func AlwaysFail(ctx context.Context, payload map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	return errors.New("this handler always fails")
}

func SleepTask(ctx context.Context, payload map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if payload == nil {
		return ErrPayloadNotFound
	}
	value, exists := payload["seconds"]
	if !exists {
		return ErrNoSecondsHanded
	}
	seconds, ok := value.(int)
	if !ok {
		return ErrInvalidSecondsType
	}
	if seconds < 0 {
		return errors.New("seconds must positive number")
	}

	timer := time.NewTimer(time.Duration(seconds) * time.Second)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
