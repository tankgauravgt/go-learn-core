package problems

import "sync"

// SafeCounter - mutex with defer
type SafeCounter struct {
    mu sync.Mutex
    m  map[string]int
}

// Inc increments the counter
func (c *SafeCounter) Inc(key string) {
    c.mu.Lock()
    defer c.mu.Unlock() // Always unlocks, even if panics between lock and unlock
    c.m[key]++
}

// Value returns current value
func (c *SafeCounter) Value(key string) int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.m[key]
}

// NewSafeCounter creates a new safe counter
func NewSafeCounter() *SafeCounter {
    return &SafeCounter{m: make(map[string]int)}
}
