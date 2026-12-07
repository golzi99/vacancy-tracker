package main

import (
	"errors"
	"fmt"
)

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation of %s failed", e.Field)
}

func main() {
	original := &ValidationError{Field: "email"}
	err := fmt.Errorf("registration failed: %w", original)

	var found *ValidationError
	if errors.As(err, &found) {
		fmt.Println(found.Field)
	}
}
