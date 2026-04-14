package problems

import "testing"
import "github.com/stretchr/testify/require"

// Require tests using testify (requires import)
// Run: go get github.com/stretchr/testify

func Multiply(a, b int) int {
    return a * b
}

func TestMultiply(t *testing.T) {
    // Without testify
    if got := Multiply(3, 4); got != 12 {
        t.Errorf("Multiply(3,4) = %d, want 12", got)
    }
    
    // With testify/require (uncomment after installing)
    // require.Equal(t, 12, Multiply(3, 4), "Multiply should work")
}
