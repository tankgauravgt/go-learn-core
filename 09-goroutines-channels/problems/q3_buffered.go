package problems

import "fmt"

// Buffered channel - doesn't block until full
func BufferedDemo() {
    ch := make(chan int, 3) // capacity = 3
    
    // These don't block (channel not full)
    ch <- 1
    ch <- 2
    ch <- 3
    
    // This would block - channel is full
    // ch <- 4
    
    fmt.Printf("Buffered channel: len=%d, cap=%d\n", len(ch), cap(ch))
    
    // Receive to make room
    v := <-ch
    fmt.Printf("Received %d\n", v)
}
