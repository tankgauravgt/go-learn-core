package problems

import "fmt"

// Deadlock scenarios

// Scenario 1: Unbuffered channel send without receive
// func Deadlock1() {
//     ch := make(chan int)
//     ch <- 1 // Blocks forever - no goroutine receiving
// }

// Scenario 2: Receive from empty unbuffered channel
// func Deadlock2() {
//     ch := make(chan int)
//     <-ch // Blocks forever - no goroutine sending
// }

// Scenario 3: Send on nil channel (blocks forever!)
// func Deadlock3() {
//     var ch chan int
//     ch <- 1 // Blocks forever - nil channel blocks
// }

// Working example: single sender, single receiver
func WorkingChannel() {
    ch := make(chan int)
    
    go func() {
        ch <- 42 // Send (blocks) until...
    }()
    
    v := <-ch // Receive (blocks) until...
    fmt.Println(v)
}
