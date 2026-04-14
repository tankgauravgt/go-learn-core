package problems

import "fmt"

// Nil Interface - subtle gotcha!

// What is the type of a nil interface?
// Answer: both type and value are nil!
func NilInterface() {
    var i interface{} // nil interface
    var s *string      // nil pointer
    
    // s is nil, but i is not (it holds nil pointer with type *string)
    // i == nil is FALSE because i has a type!
    
    // Only when both type and value are nil is interface nil
    _ = i
}

// NilMethodCall - calling method on nil interface
// This panics!
func NilMethodCall() {
    // var err error // err is nil interface
    // err.Error() // PANIC: nil pointer dereference
    
    // But:
    // var e *MyError // e is nil pointer to MyError
    // var i error = e // i is NOT nil - it holds (type: *MyError, value: nil)!
    // i.Error() // PANICS!
}
