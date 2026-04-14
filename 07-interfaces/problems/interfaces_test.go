package problems

import "testing"

func TestStringer(t *testing.T) {
    p := Person{Name: "Alice"}
    if p.String() != "Person: Alice" {
        t.Error("Person String failed")
    }
}

func TestMyError(t *testing.T) {
    err := NewMyError(1, "test")
    if err.Error() != "[1] test" {
        t.Error("MyError Error() failed")
    }
}

func TestTypeAssertion(t *testing.T) {
    s, ok := TypeAssertion("hello")
    if !ok || s != "hello" {
        t.Error("TypeAssertion failed for string")
    }
    _, ok = TypeAssertion(42)
    if ok {
        t.Error("TypeAssertion should fail for int")
    }
}

func TestTypeSwitch(t *testing.T) {
    if TypeSwitch(42) != "int: 42" {
        t.Error("TypeSwitch failed for int")
    }
    if TypeSwitch("hi") != "string: hi" {
        t.Error("TypeSwitch failed for string")
    }
}
