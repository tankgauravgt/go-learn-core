package problems

import "reflect"
import "fmt"

func IsNilValid() {
    // Nil values
    var s []int
    var m map[string]int
    var p *int
    
    sv := reflect.ValueOf(s)
    mv := reflect.ValueOf(m)
    pv := reflect.ValueOf(p)
    
    fmt.Printf("nil slice IsNil: %v, IsValid: %v\n", sv.IsNil(), sv.IsValid())
    fmt.Printf("nil map IsNil: %v, IsValid: %v\n", mv.IsNil(), mv.IsValid())
    fmt.Printf("nil ptr IsNil: %v, IsValid: %v\n", pv.IsNil(), pv.IsValid())
    
    // Zero value reflect.Value
    var zv reflect.Value
    fmt.Printf("zero Value IsNil: %v, IsValid: %v\n", zv.IsNil(), zv.IsValid())
}
