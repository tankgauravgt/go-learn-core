package problems

// Map Capacity - pre-allocation hint
func MapCapacity() {
    // Without hint - grows as needed
    m1 := make(map[string]int)
    
    // With hint - pre-allocates for expected size
    m2 := make(map[string]int, 100) // Expect ~100 entries
    
    // For bulk insertion:
    // m3 := make(map[string]int, len(entries))
    // for k, v := range entries {
    //     m3[k] = v
    // }
    
    _ = m1
    _ = m2
}
