package problems

import "fmt"
import "reflect"

// Person for reflection
type Person struct {
    Name string
    Age  int
}

// InspectStruct reflects on a struct type
func InspectStruct() {
    t := reflect.TypeOf(Person{})
    
    for i := 0; i < t.NumField(); i++ {
        f := t.Field(i)
        fmt.Printf("Field %d: %s, Type: %v, Tag: %s\n",
            i, f.Name, f.Type, f.Tag.Get("json"))
    }
}

// InspectValue reflects on a struct value
func InspectValue() {
    p := Person{Name: "Alice", Age: 30}
    v := reflect.ValueOf(p)
    
    for i := 0; i < v.NumField(); i++ {
        f := v.Field(i)
        fmt.Printf("Field %d: %v (type: %v)\n", i, f, f.Type())
    }
}
