package solutions

// Swap - multiple solutions

// Solution 1: Tuple swap (idiomatic Go, one line!)
func Swap1(a *int, b *int) {
    *a, *b = *b, *a
}

// Solution 2: Arithmetic (be careful of integer overflow!)
func Swap2(a *int, b *int) {
    *a = *a + *b
    *b = *a - *b
    *a = *a - *b
}

// Solution 3: XOR (no overflow, only works for integers)
func Swap3(a *int, b *int) {
    *a = *a ^ *b
    *b = *a ^ *b
    *a = *a ^ *b
}

// Why no temp variable? Because tuple assignment in Go allows
// simultaneous evaluation of right-hand side before assignment.
