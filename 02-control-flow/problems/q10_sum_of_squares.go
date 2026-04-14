package problems

import "math"

// SumOfSquares - return sum of squares of first n natural numbers
// Formula: 1² + 2² + ... + n² = n(n+1)(2n+1)/6
// BUT: implement it using for loop, not the formula
// Also detect potential overflow
func SumOfSquares(n int) int {
    // Your code here
    sum := 0
    for i := 1; i <= n; i++ {
        // Check for overflow - i*i could overflow for large i
        if i > math.MaxInt64/i {
            // Would overflow, could return error or max value
            break
        }
        sum += i * i
    }
    return sum
}

// SumOfSquaresFormula - the O(1) formula version
func SumOfSquaresFormula(n int) int {
    return n * (n + 1) * (2*n + 1) / 6
}

// MaxSafeN - what is the largest n we can use before i*i overflows int?
// For int64: sqrt(MaxInt64) ≈ 3037000499
// For int (32-bit on some systems): sqrt(MaxInt) ≈ 46340
func MaxSafeN() int {
    max := 1
    for {
        if max > math.MaxInt64/max {
            break
        }
        max++
    }
    return max - 1
}
