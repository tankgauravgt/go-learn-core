package problems

import "fmt"
import "reflect"

// TypeOf and ValueOf
func TypeValueDemo() {
    x := 42
    
    t := reflect.TypeOf(x) // *reflect.Type (int)
    v := reflect.ValueOf(x) // reflect.Value
    
    fmt.Printf("Type: %v, Name: %s, Kind: %v\n", t, t.Name(), t.Kind())
    fmt.Printf("Value: %v, Type: %v\n", v, v.Type())
}
