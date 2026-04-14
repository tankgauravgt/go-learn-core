package problems

import "fmt"

// Multiple panics - only first is recovered
// Second panic propagates unless explicitly handled
func MultiplePanics() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Recovered from first panic: %v\n", r)
            // If another panic happens here, it propagates up
            // We could call recover() again but it would return nil
        }
    }()
    
    panic("first panic")
    // panic("second panic") // Would be unhandled!
}
