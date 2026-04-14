package problems

import "fmt"

// Panic demonstration
func PanicDemo() {
    fmt.Println("Before panic")
    panic("something went wrong!")
    fmt.Println("After panic") // Never executes
}

// Panic can be caused by runtime errors too
func NilMapPanic() {
    var m map[string]int
    m["key"] = 42 // PANIC: assignment to entry in nil map
}
