package problems

// Stack - LIFO using slice internally
type Stack struct {
    items []int
}

// NewStack creates a new stack
func NewStack() *Stack {
    return &Stack{items: make([]int, 0)}
}

// Push adds an item
func (s *Stack) Push(item int) {
    s.items = append(s.items, item)
}

// Pop removes and returns top item
func (s *Stack) Pop() (int, bool) {
    if len(s.items) == 0 {
        return 0, false
    }
    top := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return top, true
}

// IsEmpty returns true if stack is empty
func (s *Stack) IsEmpty() bool {
    return len(s.items) == 0
}

// Size returns number of items
func (s *Stack) Size() int {
    return len(s.items)
}
