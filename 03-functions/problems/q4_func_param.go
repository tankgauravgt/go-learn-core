package problems

// ApplyTwice - apply a function twice to a value
func ApplyTwice(f func(int) int, x int) int {
    // Your code here
    return f(f(x))
}

// Example:
// ApplyTwice(func(x int) int { return x + 1 }, 5) = 7
