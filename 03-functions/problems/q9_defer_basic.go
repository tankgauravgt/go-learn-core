package problems

import "fmt"

// Defer demonstrates that defer executes after return
// LIFO order: last deferred runs first
func DeferShowcase() string {
    var result string
    
    defer func() {
        result += " FIRST" // Runs third (LIFO)
    }()
    
    defer func() {
        result += " SECOND" // Runs second
    }()
    
    defer func() {
        result += " THIRD" // Runs first
    }()
    
    result = "BASE"
    return result // After return, defers run
    // Output: "BASE THIRD SECOND FIRST"
}

// DeferWithArgs - demonstrate that defer evaluates args immediately
func DeferWithArgs() int {
    i := 0
    defer fmt.Println("Deferred with i =", i) // Prints 0, not 1
    i++
    return i
}
