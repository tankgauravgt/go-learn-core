package problems

import "testing"
import "reflect"

func TestSetValue(t *testing.T) {
    x := 5
    SetValue(&x, 10)
    if x != 10 {
        t.Errorf("SetValue failed, x = %d, want 10", x)
    }
}

func TestKindVsType(t *testing.T) {
    var x MyInt = 42
    t := reflect.TypeOf(x)
    if t.Kind() != reflect.Int {
        t.Error("MyInt Kind should be Int")
    }
    if t.Name() != "MyInt" {
        t.Error("MyInt Name should be MyInt")
    }
}
