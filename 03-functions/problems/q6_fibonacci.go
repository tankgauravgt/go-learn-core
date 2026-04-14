package problems

// Fibonacci with Memoization
// Create a closure-based memoized fibonacci

// FibMemo returns a memoized fibonacci function
func FibMemo() func(int) int {
    // Your code here
    memo := make(map[int]int)
    
    var fib func(int) int
    fib = func(n int) int {
        if n <= 1 {
            return n
        }
        if val, ok := memo[n]; ok {
            return val
        }
        memo[n] = fib(n-1) + fib(n-2)
        return memo[n]
    }
    
    return fib
}

// NaiveFib - slow recursive fibonacci for comparison
func NaiveFib(n int) int {
    if n <= 1 {
        return n
    }
    return NaiveFib(n-1) + NaiveFib(n-2)
}
