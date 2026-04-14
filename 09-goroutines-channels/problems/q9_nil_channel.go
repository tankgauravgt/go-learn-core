package problems

import "fmt"

// Nil channel - send and receive block forever
func NilChannel() {
    var ch chan int // nil channel
    
    // Using nil channel in select - case is never selected
    select {
    case <-ch:
        fmt.Println("Received")
    case ch <- 42:
        fmt.Println("Sent")
    default:
        fmt.Println("Default (nil channel blocks)")
    }
}
