package problems

import "fmt"

// Error Wrapping - using %w
func ReadFile(filename string) error {
    if filename == "" {
        return fmt.Errorf("filename cannot be empty: %w", fmt.Errorf("missing filename"))
    }
    return nil
}

// Outer returns an error wrapped twice
func Outer() error {
    inner := fmt.Errorf("inner error")
    return fmt.Errorf("outer: %w", inner)
}
