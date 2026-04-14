package problems

import "fmt"

// Type Inference Explorer
// Use fmt.Printf with %T to print each value's inferred type

func PrintInferredTypes() {
    values := []interface{}{
        42,           // What type?
        42.0,         // What type?
        42.0 + 0.0i,  // What type?
        "hello",      // What type?
        'a',          // What type? (rune vs byte!)
        true,         // What type?
        []int{1, 2, 3}, // What type?
        map[string]int{"a": 1}, // What type?
    }
    
    // Use %T format specifier to print each type
    for _, v := range values {
        // Your code here
        fmt.Printf("%T: %v\n", v, v)
    }
}
