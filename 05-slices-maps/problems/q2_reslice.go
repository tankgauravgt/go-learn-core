package problems

// Slice Copy - copy function
func SliceCopy() {
    src := []int{1, 2, 3, 4, 5}
    dst := make([]int, 2)
    
    n := copy(dst, src)
    
    // n = 2 (min(len(dst), len(src)))
    // dst is now [1, 2]
    // src is unchanged
    
    _ = n // number of elements copied
}
