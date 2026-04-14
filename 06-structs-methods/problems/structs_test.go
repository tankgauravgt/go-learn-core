package problems

import "testing"

func TestRectangle(t *testing.T) {
    r := Rectangle{Width: 10, Height: 5}
    if r.Area() != 50 {
        t.Error("Area failed")
    }
    if r.Perimeter() != 30 {
        t.Error("Perimeter failed")
    }
}

func TestCounter(t *testing.T) {
    c := NewCounter()
    if c.GetValue() != 0 {
        t.Error("Initial value should be 0")
    }
    c.Increment()
    c.Increment()
    if c.GetValue() != 2 {
        t.Error("After 2 increments, value should be 2")
    }
    c.Reset()
    if c.GetValue() != 0 {
        t.Error("After reset, value should be 0")
    }
}

func TestStack(t *testing.T) {
    s := NewStack()
    if !s.IsEmpty() {
        t.Error("New stack should be empty")
    }
    s.Push(1)
    s.Push(2)
    if s.Size() != 2 {
        t.Error("Size should be 2")
    }
    v, ok := s.Pop()
    if !ok || v != 2 {
        t.Errorf("Pop should return 2, got %d, ok=%v", v, ok)
    }
}
