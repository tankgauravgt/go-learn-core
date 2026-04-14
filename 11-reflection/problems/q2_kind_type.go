package problems

import "fmt"
import "reflect"

// MyInt - named type
type MyInt int

// Kind vs Type demonstration
func KindVsType() {
    var x MyInt = 42
    
    t := reflect.TypeOf(x)
    v := reflect.ValueOf(x)
    
    fmt.Printf("Type: %v (the named type)\n", t)          // main.MyInt
    fmt.Printf("Kind: %v (the underlying type)\n", t.Kind()) // int
    fmt.Printf("Value: %v, CanInt: %v\n", v, v.CanInt())  // 42, true (value is settable)
}
