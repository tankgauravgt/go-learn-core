package problems

import "errors"
import "fmt"

type MultiError struct {
    errs []error
}

func (m *MultiError) Add(err error) {
    if err != nil {
        m.errs = append(m.errs, err)
    }
}

func (m *MultiError) Error() string {
    if len(m.errs) == 0 {
        return ""
    }
    return fmt.Sprintf("%d errors occurred", len(m.errs))
}

func (m *MultiError) HasErrors() bool {
    return len(m.errs) > 0
}

// CollectErrors - validates multiple fields
func CollectErrors(name string, age int) error {
    m := &MultiError{}
    
    if name == "" {
        m.Add(errors.New("name is required"))
    }
    if age < 0 {
        m.Add(errors.New("age cannot be negative"))
    }
    if age > 150 {
        m.Add(errors.New("age is unrealistic"))
    }
    
    if m.HasErrors() {
        return m
    }
    return nil
}
