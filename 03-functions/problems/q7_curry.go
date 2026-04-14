package problems

// Curry - curried add function
// add(a)(b) returns a + b
func Add(a int) func(int) int {
    // Your code here
    return func(b int) int {
        return a + b
    }
}

// Bonus: curry multiply
func Multiply(a int) func(int) int {
    return func(b int) int {
        return a * b
    }
}
