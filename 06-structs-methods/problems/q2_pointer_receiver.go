package problems

// Counter - pointer receiver demo
type Counter struct {
    value int
}

// Increment increments the counter
func (c *Counter) Increment() {
    c.value++
}

// Reset resets counter to zero
func (c *Counter) Reset() {
    c.value = 0
}

// GetValue returns current value
func (c *Counter) GetValue() int {
    return c.value
}

// NewCounter creates a new counter
func NewCounter() *Counter {
    return &Counter{value: 0}
}
