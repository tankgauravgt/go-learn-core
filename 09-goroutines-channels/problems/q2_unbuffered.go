package problems

import "fmt"

// Unbuffered channel - send blocks until receive
func UnbufferedDemo() {
    ch := make(chan int)
    
    go func() {
        // This send blocks until someone receives
        ch <- 42
        fmt.Println("Sent 42")
    }()
    
    // This receive blocks until someone sends
    v := <-ch
    fmt.Printf("Received %d\n", v)
}
