package problems

// Swap exchanges the values of two variables
// WITHOUT using a temporary variable
// Challenge: can you do it in one line?

func Swap(a *int, b *int) {
    // The classic way uses a temp variable:
    // temp := *a
    // *a = *b
    // *b = temp
    
    // But there's an arithmetic way (careful with overflow!):
    // *a = *a + *b
    // *b = *a - *b
    // *a = *a - *b
    
    // And XOR way (only works for integers, no overflow):
    // *a = *a ^ *b
    // *b = *a ^ *b
    // *a = *a ^ *b
    
    // Bonus: one-liner in Go (use tuple swap):
    // *a, *b = *b, *a  // This works in Go! Try it.
    
    *a, *b = *b, *a
}
