package handlers

import (
	"errors"
	"fmt"
)

var (
	ErrPayloadNotFound    = errors.New("payload is nil")
	ErrMessageNotFound    = errors.New("message key not found")
	ErrInvalidMessageType = errors.New("message must be a string")
	ErrInvalidSumType     = errors.New("all values must be integers")
)

func PrintMessage(payload map[string]any) error {
	if payload == nil {
		return ErrPayloadNotFound
	}

	message, exists := payload["message"]
	if !exists {
		return ErrMessageNotFound
	}

	message, ok := payload["message"].(string)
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

func CalculateSum(payload map[string]any) error {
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

func AlwaysFail(payload map[string]any) error {
	return errors.New("this handler always fails")
}
