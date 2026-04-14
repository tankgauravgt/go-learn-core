package problems

import "fmt"

// Panic in defer - second panic wins
func PanicInDefer() {
    defer func() {
        panic("second panic")
    }()
    
    panic("first panic")
}

// Recover from first panic, but second panic still occurs
func RecoverFromFirstPanic() (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)
            // But if we panic again here, it supersedes
        }
    }()
    
    panic("first")
}
