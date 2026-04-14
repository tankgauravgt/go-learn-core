package problems

import "fmt"

// Append Mechanics - in-place vs allocation
func AppendMechanics() {
    // Case 1: Capacity sufficient
    s1 := make([]int, 3, 10)
    fmt.Printf("Before append (cap=10): len=%d, cap=%d\n", len(s1), cap(s1))
    s1 = append(s1, 1, 2, 3)
    fmt.Printf("After append: len=%d, cap=%d (same underlying array)\n", len(s1), cap(s1))
    
    // Case 2: Capacity exceeded - new allocation
    s2 := make([]int, 3, 5)
    fmt.Printf("Before append (cap=5): len=%d, cap=%d\n", len(s2), cap(s2))
    s2 = append(s2, 1, 2, 3) // exceeds capacity
    fmt.Printf("After append: len=%d, cap=%d (new array!)\n", len(s2), cap(s2))
}
