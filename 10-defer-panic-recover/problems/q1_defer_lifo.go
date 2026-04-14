package problems

import "fmt"

// Defer LIFO - last in, first out
func DeferLIFO() string {
    result := "start"
    
    defer func() { result += " 1" }()  // Runs 3rd
    defer func() { result += " 2" }()  // Runs 2nd
    defer func() { result += " 3" }()  // Runs 1st
    
    return result
    // Output: "start 3 2 1"
}
