package problems

import "fmt"
import "reflect"

// Person - struct with tags
type Person struct {
    Name string `json:"name" db:"person_name"`
    Age  int    `json:"age" db:"person_age"`
}

// ReadTags demonstrates reading struct tags
func ReadTags() {
    t := reflect.TypeOf(Person{})
    
    for i := 0; i < t.NumField(); i++ {
        f := t.Field(i)
        fmt.Printf("Field: %s, JSON: %s, DB: %s\n",
            f.Name,
            f.Tag.Get("json"),
            f.Tag.Get("db"))
    }
}
