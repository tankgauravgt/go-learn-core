package problems

import "fmt"

// AnonymousStruct - defined inline
func AnonymousStruct() {
    // Defined and used inline
    point := struct {
        X int
        Y int
    }{X: 10, Y: 20}
    
    fmt.Println(point.X, point.Y)
    
    // Useful for one-off data that won't be reused
    // Often used in tests or JSON operations
}
