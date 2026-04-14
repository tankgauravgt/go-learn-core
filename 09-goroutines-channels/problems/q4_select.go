package problems

import "time"
import "fmt"

// Select with timeout
func SelectTimeout() {
    ch := make(chan string, 1)
    
    go func() {
        time.Sleep(100 * time.Millisecond)
        ch <- "result"
    }()
    
    select {
    case v := <-ch:
        fmt.Println("Received:", v)
    case <-time.After(50 * time.Millisecond):
        fmt.Println("Timeout!")
    }
}
