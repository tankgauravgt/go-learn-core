package problems

import "fmt"

// Interface Gotcha - nil check
func InterfaceGotcha() {
    // var err error = (*MyError)(nil)
    // err == nil // FALSE!
    // Because err has type *MyError, value nil
    
    // Correct way:
    // Use a method that returns nil for nil check
}

// SafeError - safe nil-checking pattern
type SafeError struct {
    msg string
}

func (e *SafeError) Error() string {
    if e == nil {
        return ""
    }
    return e.msg
}
