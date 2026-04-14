package problems

// Multiple Declaration Forms
// Write all 4 forms of variable declaration

// 1. Standalone var with type only
// var value1 int

// 2. Standalone var with initial value only (type inferred)
// var value2 = 42

// 3. Standalone var with type AND initial value
// var value3 int = 42

// 4. Short declaration (inside function only)
// value4 := 42

// Declare all four, then return them all
func DeclareAll() (int, int, int, int) {
    var value1 int          // form 1
    var value2 = 42         // form 2 (type inferred as int)
    var value3 int = 42    // form 3
    value4 := 42           // form 4
    
    // They should all be 42 and all be int
    return value1, value2, value3, value4
}
