package problems

import (
    "errors"
    "time"
)

// RetryWithBackoff retries a function with exponential backoff
func RetryWithBackoff(fn func() error, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }
        // Exponential backoff: 1ms, 2ms, 4ms, 8ms...
        time.Sleep(time.Duration(1<<uint(i)) * time.Millisecond)
    }
    return err
}

// TransientError - error that might succeed on retry
type TransientError struct {
    Msg string
}

func (e *TransientError) Error() string {
    return e.Msg
}

// IsTransient checks if error is transient
func IsTransient(err error) bool {
    var te *TransientError
    if errors.As(err, &te) {
        return true
    }
    return false
}
