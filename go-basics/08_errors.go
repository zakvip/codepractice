package main

import (
	"errors"
	"fmt"
)

// Custom error type
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "must be non-negative"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "unrealistically large"}
	}
	return nil // nil means no error
}

// errors.New for simple errors
var ErrNotFound = errors.New("not found")

func findUser(id int) (string, error) {
	users := map[int]string{1: "Alice", 2: "Bob"}
	user, ok := users[id]
	if !ok {
		return "", fmt.Errorf("user %d: %w", id, ErrNotFound) // wrap error
	}
	return user, nil
}

func main() {
	// Pattern: always check error immediately
	if err := validateAge(-5); err != nil {
		fmt.Println("Error:", err)
	}

	if err := validateAge(25); err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Age 25 is valid")
	}

	// Type assertion on error
	err := validateAge(200)
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("Field:", ve.Field)
	}

	// Wrapped errors
	user, err := findUser(1)
	fmt.Println("Found:", user, "err:", err)

	_, err = findUser(99)
	fmt.Println("err:", err)
	fmt.Println("Is ErrNotFound?", errors.Is(err, ErrNotFound))
}
