package problems

import "testing"

func TestToCelsius(t *testing.T) {
    tests := []struct {
        f   Fahrenheit
        want Celsius
    }{
        {32, 0},
        {212, 100},
        {0, -17.777777777777778},
    }
    for _, tt := range tests {
        got := ToCelsius(tt.f)
        if got != tt.want {
            t.Errorf("ToCelsius(%v) = %v, want %v", tt.f, got, tt.want)
        }
    }
}

func TestToFahrenheit(t *testing.T) {
    tests := []struct {
        c   Celsius
        want Fahrenheit
    }{
        {0, 32},
        {100, 212},
        {-40, -40}, // special case!
    }
    for _, tt := range tests {
        got := ToFahrenheit(tt.c)
        if got != tt.want {
            t.Errorf("ToFahrenheit(%v) = %v, want %v", tt.c, got, tt.want)
        }
    }
}

func TestSwap(t *testing.T) {
    a, b := 5, 10
    Swap(&a, &b)
    if a != 10 || b != 5 {
        t.Errorf("Swap(5, 10) = (%d, %d), want (10, 5)", a, b)
    }
}

func TestDeclareAll(t *testing.T) {
    v1, v2, v3, v4 := DeclareAll()
    if v1 != 42 || v2 != 42 || v3 != 42 || v4 != 42 {
        t.Errorf("DeclareAll() = (%d, %d, %d, %d), want all 42", v1, v2, v3, v4)
    }
}

func TestGetConstants(t *testing.T) {
    kb, mb, gb, tb, seq1, seq2, seq3, _, _, _, _ := GetConstants()
    
    if kb != 1024 {
        t.Errorf("KB = %d, want 1024", kb)
    }
    if mb != 1048576 {
        t.Errorf("MB = %d, want 1048576", mb)
    }
    if gb != 1073741824 {
        t.Errorf("GB = %d, want 1073741824", gb)
    }
    if tb != 1099511627776 {
        t.Errorf("TB = %d, want 1099511627776", tb)
    }
    
    if seq1 != 1 || seq2 != 2 || seq3 != 3 {
        t.Errorf("Seq values = (%d, %d, %d), want (1, 2, 3)", seq1, seq2, seq3)
    }
}
