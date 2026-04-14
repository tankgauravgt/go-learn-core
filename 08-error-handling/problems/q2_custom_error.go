package problems

import "fmt"

// ValidationError - custom error with fields
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
    return &ValidationError{Field: field, Message: message}
}

// ValidateName checks if name is valid
func ValidateName(name string) error {
    if name == "" {
        return NewValidationError("name", "cannot be empty")
    }
    if len(name) < 2 {
        return NewValidationError("name", "too short")
    }
    return nil
}
