package problems

import "fmt"
import "runtime"

// RecoverWithStack logs panic and continues
func RecoverWithStack() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Panic recovered: %v\n", r)
            buf := make([]byte, 4096)
            runtime.Stack(buf, false)
            fmt.Printf("Stack trace:\n%s\n", string(buf))
        }
    }()
    
    panic("oops!")
}

// RunSafely executes function, recovers from any panic
func RunSafely(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic recovered: %v", r)
        }
    }()
    
    fn()
    return nil
}
