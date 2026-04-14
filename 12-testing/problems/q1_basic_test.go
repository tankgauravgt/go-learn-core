package problems

import "testing"

// Basic test for Reverse
func TestReverse(t *testing.T) {
    if Reverse("hello") != "olleh" {
        t.Error("Reverse(\"hello\") should be \"olleh\"")
    }
    if Reverse("ab") != "ba" {
        t.Error("Reverse(\"ab\") should be \"ba\"")
    }
}
