package problems

import "testing"

func TestDeferLIFO(t *testing.T) {
    result := DeferLIFO()
    // Should end with "1 2 3" in reverse order
    if result != "start 3 2 1" {
        t.Errorf("DeferLIFO = %q, want %q", result, "start 3 2 1")
    }
}

func TestSafeCounter(t *testing.T) {
    c := NewSafeCounter()
    c.Inc("test")
    c.Inc("test")
    if c.Value("test") != 2 {
        t.Error("SafeCounter Inc failed")
    }
}
