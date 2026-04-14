package problems

import "reflect"
import "fmt"

// SetValue through reflection
func SetValue(i interface{}, newVal int) {
    v := reflect.ValueOf(i) // v is not settable!
    
    // Must use pointer to make it settable
    if v.Kind() != reflect.Ptr {
        fmt.Println("Not a pointer!")
        return
    }
    
    v = v.Elem() // dereference
    
    if !v.CanSet() {
        fmt.Println("Cannot set value!")
        return
    }
    
    switch v.Kind() {
    case reflect.Int:
        v.SetInt(int64(newVal))
    case reflect.String:
        v.SetString(fmt.Sprintf("%d", newVal))
    }
}
