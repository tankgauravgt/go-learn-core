package solutions

import "fmt"

func DeferShowcase() string {
    var result string
    
    defer func() {
        result += " FIRST"
    }()
    
    defer func() {
        result += " SECOND"
    }()
    
    defer func() {
        result += " THIRD"
    }()
    
    result = "BASE"
    return result
    // Output: "BASE THIRD SECOND FIRST"
}

func DeferWithArgs() int {
    i := 0
    defer fmt.Println("Deferred with i =", i) // Prints 0
    i++
    return i
}
