package solutions

// Four declaration forms - all produce an int with value 42

func DeclareAll() (int, int, int, int) {
    // Form 1: var with type only (zero value)
    var value1 int
    value1 = 42
    
    // Form 2: var with inferred type
    var value2 = 42
    
    // Form 3: var with both type and initial value
    var value3 int = 42
    
    // Form 4: short declaration (only in function scope)
    value4 := 42
    
    return value1, value2, value3, value4
}

// Note: Form 1 without assignment gives 0 (zero value).
// That's why we assigned 42 separately.
// In practice, you'd just use the short form (4) in real code.
