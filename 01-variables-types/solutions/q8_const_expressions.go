package solutions

import (
    "errors"
    "math"
    "time"
)

// Why constants fail - explanation

// These work because they're evaluated at compile time:
const X = 1
const Y = 2
const Z = X + Y // Compiler computes this as 3

// These FAIL because they require runtime function calls:
// const A = math.Sqrt(4)     // Error! math.Sqrt must execute at runtime
// const B = time.Now().Unix() // Error! time.Now() must execute at runtime

// len() is special - it's a compiler intrinsic for constant expressions:
const StrLen = len("hello") // Works! Compiler can evaluate this.

// The key insight: Go constants are "manifest constants" - the compiler
// must be able to compute their exact value at compile time.
// Function calls cannot be evaluated until runtime.

func ExplainWhyConstantsFail() error {
    // Runtime values work fine:
    runtimeA := math.Sqrt(4) // 2.0
    runtimeB := time.Now().Unix()
    
    _ = runtimeA
    _ = runtimeB
    
    return errors.New(`Answer: Go constants must be compile-time known.
    - math.Sqrt is a function call = runtime execution
    - time.Now().Unix() is a function call = runtime execution
    - 1+2 is pure arithmetic = compiler can compute it
    - len("hello") is a special compiler builtin = known at compile time`)
}
