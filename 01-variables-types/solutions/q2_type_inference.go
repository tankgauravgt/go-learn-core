package solutions

import "fmt"

// Type Inference Explorer - Solutions

func PrintInferredTypes() {
    values := []interface{}{
        42,              // int
        42.0,            // float64
        42.0 + 0.0i,     // complex128
        "hello",         // string
        'a',             // rune (int32), NOT byte!
        true,            // bool
        []int{1, 2, 3},  // []int
        map[string]int{"a": 1}, // map[string]int
    }
    
    for _, v := range values {
        fmt.Printf("%T: %v\n", v, v)
    }
}

// Output:
// int: 42
// float64: 42
// complex128: (42+0i)
// string: hello
// int32: 97   <-- 'a' is a rune, not a byte!
// bool: true
// []int: [1 2 3]
// map[string]int: map[a:1]

// Key insight: 'a' (single quotes) is a rune/character constant
// "a" (double quotes) is a string containing one character
