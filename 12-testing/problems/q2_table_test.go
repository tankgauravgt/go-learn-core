package problems

import "testing"

// Table-driven tests for Reverse
func TestReverseTable(t *testing.T) {
    tests := []struct {
        name  string
        input string
        want  string
    }{
        {"simple", "hello", "olleh"},
        {"single", "a", "a"},
        {"palindrome", "radar", "radar"},
        {"empty", "", ""},
        {"unicode", "hello", "olleh"},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Reverse(tt.input)
            if got != tt.want {
                t.Errorf("Reverse(%q) = %q, want %q", tt.input, got, tt.want)
            }
        })
    }
}
