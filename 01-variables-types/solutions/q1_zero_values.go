package solutions

// Zero Value Detective - Answers

var (
    a int         // value: 0, address: &a (package-level, can't take address in init)
    b string      // value: "", address: &b
    c bool        // value: false, address: &c
    d float64     // value: 0.0, address: &d
    e []int       // value: nil (a nil slice), address: &e
    f map[string]int // value: nil (a nil map), address: &f
)

func Q1Main() {
    g := 0       // value: 0, address: &g
    h := ""      // value: "", address: &h
    i := false   // value: false, address: &i
    j := 0.0     // value: 0.0, address: &j
    
    // Printing nil slices/maps:
    // fmt.Println(e) // [] (empty printed, but underlying slice is nil)
    // fmt.Println(f) // map[] (empty printed, but map is nil)
    // BUT: e[0] = 1 // PANIC: runtime error: index out of range [0] with length 0
    // BUT: f["key"] = 1 // PANIC: assignment to entry in nil map
    
    // Key insight: nil slice can be appended to, but can't index
    // nil map can be read from (returns zero value), but can't write
    _ = g
    _ = h
    _ = i
    _ = j
}
