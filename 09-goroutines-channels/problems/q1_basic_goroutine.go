package problems

import (
    "fmt"
    "sync"
)

// Basic goroutine with WaitGroup
func BasicGoroutine() {
    var wg sync.WaitGroup
    
    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            fmt.Printf("Goroutine %d done\n", id)
        }(i)
    }
    
    wg.Wait() // Wait for all goroutines
    fmt.Println("All done!")
}
