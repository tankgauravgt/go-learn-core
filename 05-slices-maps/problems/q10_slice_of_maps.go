package problems

// Slice of Maps - nested structure
func SliceOfMaps() {
    // Each map in the slice is independent
    slice := make([]map[string]int, 3)
    
    // Initialize each map
    for i := range slice {
        slice[i] = make(map[string]int)
    }
    
    // Add data
    slice[0]["a"] = 1
    slice[1]["b"] = 2
    slice[2]["c"] = 3
    
    _ = slice
}
