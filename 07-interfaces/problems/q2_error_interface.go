package problems

import "fmt"

// MyError - custom error with additional context
type MyError struct {
    Message string
    Code    int
}

func (e *MyError) Error() string {
    return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// NewMyError creates a new MyError
func NewMyError(code int, message string) *MyError {
    return &MyError{Code: code, Message: message}
}

// ValidateAge returns error for invalid age
func ValidateAge(age int) error {
    if age < 0 {
        return NewMyError(1, "age cannot be negative")
    }
    if age > 150 {
        return NewMyError(2, "age exceeds maximum")
    }
    return nil
}
