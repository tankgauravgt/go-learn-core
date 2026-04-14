package problems

import "testing"

func TestPhonebook(t *testing.T) {
    pb := NewPhonebook()
    pb.Add("Alice", "123")
    
    phone, ok := pb.Get("Alice")
    if !ok || phone != "123" {
        t.Error("Phonebook Get failed")
    }
    
    pb.Delete("Alice")
    _, ok = pb.Get("Alice")
    if ok {
        t.Error("Phonebook Delete failed")
    }
}

func TestMapBasics(t *testing.T) {
    m := make(map[string]int)
    m["a"] = 1
    
    if m["a"] != 1 {
        t.Error("Map insert failed")
    }
    
    delete(m, "a")
    if m["a"] != 0 {
        t.Error("Map delete failed")
    }
}
