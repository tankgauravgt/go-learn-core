package problems

import "reflect"

func MapReflection() {
    m := map[string]int{"a": 1, "b": 2}
    
    v := reflect.ValueOf(m)
    
    // Iterate keys
    for _, key := range v.MapKeys() {
        value := v.MapIndex(key)
        _ = key.String()
        _ = value.Int()
    }
}
