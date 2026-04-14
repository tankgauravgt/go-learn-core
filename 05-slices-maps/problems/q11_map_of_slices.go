package problems

// Map of Slices - each key has a list of values
func MapOfSlices() {
    m := make(map[string][]int)
    
    // Append values
    m["fruits"] = append(m["fruits"], 1, 2, 3)
    m["vegetables"] = append(m["vegetables"], 4, 5)
    
    // But careful - first append to nil slice is OK
    // It creates the slice automatically
    m["grains"] = append(m["grains"], 6, 7)
    
    // Iterating
    for key, values := range m {
        for i, v := range values {
            _ = i
            _ = v
        }
    }
}
