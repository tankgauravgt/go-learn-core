package problems

import "fmt"

type Adder struct {
    base int
}

// Add returns (base + value)
func (a Adder) Add(value int) int {
    return a.base + value
}

// Method Value - bind method to specific instance
func MethodValueDemo() {
    a := Adder{base: 10}
    
    // Method value - a.Add is a function that already has a bound
    addTo10 := a.Add // value of type func(int) int
    
    fmt.Println(addTo10(5)) // 15
    
    // Method expression - get function from method
    // Requires explicit receiver
    fn := Adder.Add // value of type func(Adder, int) int
    
    fmt.Println(fn(a, 5)) // 15
}
