package problems

import "testing"

// Subtests for IsPalindrome
func TestIsPalindromeSubtests(t *testing.T) {
    // Helper function
    check := func(t *testing.T, input, want string) {
        got := Reverse(input)
        if got != want {
            t.Errorf("Reverse(%q) = %q, want %q", input, got, want)
        }
    }
    
    t.Run("positive", func(t *testing.T) {
        check(t, "hello", "olleh")
    })
    
    t.Run("palindrome", func(t *testing.T) {
        check(t, "radar", "radar")
    })
    
    t.Run("empty", func(t *testing.T) {
        check(t, "", "")
    })
}
