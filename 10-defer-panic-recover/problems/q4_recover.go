package problems

import "fmt"

// Recover stops a panic from crashing
func SafePanic() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Printf("Recovered from: %v\n", r)
        }
    }()
    
    panic("intentional panic!")
    fmt.Println("This won't print")
}

func SafeNilMap() (result int) {
    defer func() {
        if r := recover(); r != nil {
            result = -1 // Default value on panic
        }
    }()
    
    var m map[string]int
    return m["key"] // Panics - reading from nil map doesn't panic
    // Actually, reading from nil map returns zero value (0)
    // Writing to nil map panics
}
