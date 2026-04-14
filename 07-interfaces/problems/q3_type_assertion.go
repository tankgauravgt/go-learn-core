package problems

// Type Assertion - extract concrete type from interface

func TypeAssertion(i interface{}) (string, bool) {
    // Unsafe - panics if wrong type
    // s := i.(string)
    
    // Safe - returns ok
    s, ok := i.(string)
    if !ok {
        return "", false
    }
    return s, true
}

func UnsafeAssertion(i interface{}) string {
    return i.(string) // panics if not string!
}
