package problems

import "fmt"

// Map Iteration - random order!
func MapIteration() {
    m := map[string]int{
        "a": 1,
        "b": 2,
        "c": 3,
        "d": 4,
    }
    
    fmt.Println("First iteration:")
    for k, v := range m {
        fmt.Printf("  %s: %d\n", k, v)
    }
    
    fmt.Println("Second iteration (order may differ!):")
    for k, v := range m {
        fmt.Printf("  %s: %d\n", k, v)
    }
}
