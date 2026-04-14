package problems

import (
    "errors"
    "math"
    "time"
)

// Iota Mastery - Complete the constant groups below

const (
    // 1. KB, MB, GB, TB - powers of 1024 using iota
    // KB should be 1024, MB should be 1024*1024, etc.
    _ = iota
    KB
    MB
    GB
    TB
)

const (
    // 2. Sequential numbers starting at 1
    // Seq1 = 1, Seq2 = 2, Seq3 = 3
    // Your code here (use iota starting at 1)
)

const (
    // 3. Blank, Skip, Blank, Continue
    // Line 1: Blank = 0
    // Line 2: Skip (use blank identifier)
    // Line 3: Blank = 2
    // Line 4: Continue = 3
    // Your code here
)

// GetConstants returns the values of the constants above
func GetConstants() (kb, mb, gb, tb int, seq1, seq2, seq3 int, blank1, skip, blank2, continueVal int) {
    return KB, MB, GB, TB,
           Seq1, Seq2, Seq3,
           Blank, Skip, Blank2, Continue
}

// WhyDoesThisFail demonstrates why some expressions can't be constants
func WhyDoesThisFail() error {
    // const A = math.Sqrt(4) // Error: undefined - math.Sqrt is a function call
    // const B = time.Now().Unix() // Error: function call not allowed
    
    // But these work:
    const C = 1 + 2
    const D = "hello" + "world"
    const E = len("hello")
    
    _ = C
    _ = D
    _ = E
    _ = math.Pi // This works because it's a constant, not a function call
    
    return errors.New("explain in a comment: why can E use len() but time.Now() fails?")
}
