package problems

import (
    "errors"
    "math"
    "time"
)

// Constant Expression Evaluator
// Why does this work?

const X = 1
const Y = 2
const Z = X + Y // Z = 3 - evaluated at compile time!

// Why does this FAIL?
// const A = math.Sqrt(4)  // Compile error!
// const B = time.Now().Unix() // Compile error!

// Write a function that explains WHY these fail
func ExplainWhyConstantsFail() error {
    // Write your explanation as comments
    // Then demonstrate the difference with runtime values
    
    // Runtime values (these work fine):
    runtimeA := math.Sqrt(4)
    runtimeB := time.Now().Unix()
    
    // But these compile-time constants don't:
    // const C = math.Sqrt(4)     // why fails?
    // const D = time.Now().Unix() // why fails?
    
    // Key insight: Go constants are NUMERICAL values known at compile time
    // - math.Sqrt is a function that MUST be called at runtime
    // - time.Now().Unix() is also runtime
    // - But 1+2 can be evaluated by the compiler itself
    
    _ = runtimeA
    _ = runtimeB
    
    return errors.New("constants must be compile-time known; function calls are runtime")
}
