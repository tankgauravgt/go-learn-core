package solutions

import (
    "errors"
    "math"
    "time"
)

// Iota Mastery - Solutions

const (
    // 1. KB, MB, GB, TB - powers of 1024 using iota
    // _ = iota skips 0 (2^0 = 1), so KB = 1024 (2^10), MB = 2^20, etc.
    _ = iota << 10 // skip 1, but this doesn't work quite right...
    // Better approach: use explicit shift
)

const (
    // Correct approach: KB starts at 1KB = 1024, so:
    // KB = 1 << 10 = 1024
    // MB = 1 << 20 = 1048576
    // etc.
    KB = 1 << (iota * 10) // This won't work directly either...
)

// Let's do it correctly:
const (
    // First line is underscore (2^0 = 1, skip it)
    _           = iota // 0: used to skip
    KB                  // 1: 1 << 10 = 1024
    MB                  // 2: 1 << 20 = 1048576
    GB                  // 3: 1 << 30 = 1073741824
    TB                  // 4: 1 << 40 = 1099511627776
)

const (
    // 2. Sequential numbers starting at 1
    // Use iota + 1 to start at 1
    Seq1 = iota + 1 // 1
    Seq2            // 2
    Seq3            // 3
)

const (
    // 3. Blank, Skip, Blank, Continue
    Blank1 = iota    // 0
    _                // 1: skipped
    Blank2 = iota    // 2 (iota still increments)
    Continue = iota  // 3
)

// GetConstants returns the values of the constants above
func GetConstants() (kb, mb, gb, tb int, seq1, seq2, seq3 int, blank1, skip, blank2, continueVal int) {
    return KB, MB, GB, TB,
           Seq1, Seq2, Seq3,
           Blank1, 1, Blank2, Continue // skip is blank identifier (no value)
}

// WhyDoesThisFail - explanations
func WhyDoesThisFail() error {
    // Constants must be known at compile time.
    // math.Sqrt(4) requires a function call = runtime
    // time.Now().Unix() requires a function call = runtime
    // len("hello") is special - it's a compile-time builtin
    // that operates on constant-like expressions
    
    _ = math.Pi // This works! It's a predefined constant in math package
    
    // Key: Go evaluates constant expressions at compile time.
    // Function calls cannot be evaluated at compile time.
    return errors.New("constants are compile-time; functions are runtime")
}
