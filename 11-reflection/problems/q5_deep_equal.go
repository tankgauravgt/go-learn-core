package problems

import "reflect"

func DeepEqualDemo() {
    // Primitives
    a, b := 42, 42
    _ = reflect.DeepEqual(a, b) // true
    
    // Slices
    s1 := []int{1, 2, 3}
    s2 := []int{1, 2, 3}
    s3 := []int{1, 2, 4}
    _ = reflect.DeepEqual(s1, s2) // true
    _ = reflect.DeepEqual(s1, s3) // false
    
    // Maps
    m1 := map[string]int{"a": 1}
    m2 := map[string]int{"a": 1}
    _ = reflect.DeepEqual(m1, m2) // true
    
    // Structs
    type P struct{ Name string }
    p1 := P{Name: "Alice"}
    p2 := P{Name: "Alice"}
    _ = reflect.DeepEqual(p1, p2) // true
}
