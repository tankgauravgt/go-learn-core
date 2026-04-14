package problems

// Sender - send-only channel (can't receive)
func Sender(ch chan<- int) {
    ch <- 42 // OK
    // <-ch // compile error: cannot receive from send-only channel
}

// Receiver - receive-only channel (can't send)
func Receiver(ch <-chan int) int {
    v := <-ch // OK
    // ch <- 42 // compile error: cannot send to receive-only channel
    return v
}
