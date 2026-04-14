package problems

// Map Delete - safe deletion
func MapDelete() {
    m := map[string]int{
        "a": 1,
        "b": 2,
    }
    
    // Delete existing key
    delete(m, "a")
    
    // Delete non-existent key - no error!
    delete(m, "z")
    
    _ = m // m is now {"b": 2}
}

// Reading from nil map is safe (returns zero)
// Writing to nil map PANICS!
func NilMapPanic() {
    var m map[string]int
    // Reading is fine
    _ = m["a"] // returns 0, no panic
    
    // Writing panics!
    // m["a"] = 1 // PANIC: assignment to entry in nil map
}
