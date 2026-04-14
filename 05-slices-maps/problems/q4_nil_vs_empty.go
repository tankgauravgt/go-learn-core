package problems

import "fmt"

// nil vs Empty - key differences
func NilVsEmpty() {
    var nilSlice []int          // nil slice
    emptyLiteral := []int{}    // empty slice, nil=false
    emptyMade := make([]int, 0) // empty slice, nil=false
    
    fmt.Printf("nilSlice: len=%d, cap=%d, nil=%v\n", len(nilSlice), cap(nilSlice), nilSlice == nil)
    fmt.Printf("emptyLiteral: len=%d, cap=%d, nil=%v\n", len(emptyLiteral), cap(emptyLiteral), emptyLiteral == nil)
    fmt.Printf("emptyMade: len=%d, cap=%d, nil=%v\n", len(emptyMade), cap(emptyMade), emptyMade == nil)
    
    // Appending to nil slice works fine
    nilSlice = append(nilSlice, 1)
    fmt.Printf("After append to nilSlice: %v\n", nilSlice)
}
