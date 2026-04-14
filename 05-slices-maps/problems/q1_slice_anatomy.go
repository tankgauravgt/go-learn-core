package problems

import "fmt"

// Slice Anatomy - explore slice internals
func SliceAnatomy() {
    // make with length only
    s1 := make([]int, 5)
    fmt.Printf("make([]int, 5): len=%d, cap=%d\n", len(s1), cap(s1))
    
    // make with length and capacity
    s2 := make([]int, 5, 10)
    fmt.Printf("make([]int, 5, 10): len=%d, cap=%d\n", len(s2), cap(s2))
    
    // slice literal
    s3 := []int{1, 2, 3, 4, 5}
    fmt.Printf("[]int{1,2,3,4,5}: len=%d, cap=%d\n", len(s3), cap(s3))
    
    // nil slice
    var nilSlice []int
    fmt.Printf("var s []int: len=%d, cap=%d, isNil=%v\n", len(nilSlice), cap(nilSlice), nilSlice == nil)
}

// SliceReSlicing demonstrates shared underlying array
func SliceReSlicing() {
    original := []int{1, 2, 3, 4, 5}
    fmt.Printf("original: %v\n", original)
    
    sub := original[1:4]
    fmt.Printf("original[1:4]: %v\n", sub)
    
    // Modify through sub
    sub[0] = 42
    fmt.Printf("After sub[0]=42, original: %v\n", original)
    fmt.Printf("After sub[0]=42, sub: %v\n", sub)
    
    // Both point to same underlying array!
}
