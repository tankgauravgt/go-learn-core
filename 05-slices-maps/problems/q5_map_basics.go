package problems

// Map Basics - CRUD operations
func MapBasics() {
    m := make(map[string]int)
    
    // Insert
    m["alice"] = 30
    m["bob"] = 25
    
    // Retrieve
    age := m["alice"]
    _ = age // 30
    
    // Check existence
    val, ok := m["charlie"]
    if !ok {
        // charlie not in map
        val = 0 // returns zero value
    }
    _ = val
    
    // Delete
    delete(m, "bob")
    
    // Iterate
    for key, value := range m {
        fmt.Printf("%s: %d\n", key, value)
    }
}
