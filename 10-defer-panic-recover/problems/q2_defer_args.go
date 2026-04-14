package problems

import "fmt"

// Defer arguments are evaluated immediately
func DeferArgs() int {
    i := 1
    
    defer fmt.Printf("Deferred i = %d\n", i)  // Prints: i = 1 (evaluated now!)
    i = 2
    return i
    // Output: Deferred i = 1
}

// But if you defer a closure that references the variable...
func DeferClosure() int {
    i := 1
    
    defer func() {
        fmt.Printf("Deferred closure i = %d\n", i)  // Prints: i = 2 (evaluated at end!)
    }()
    
    i = 2
    return i
    // Output: Deferred closure i = 2
}
