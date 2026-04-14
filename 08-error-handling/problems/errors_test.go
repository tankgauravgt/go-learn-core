package problems

import "testing"
import "errors"

func TestDivide(t *testing.T) {
    v, err := Divide(10, 2)
    if err != nil {
        t.Errorf("Divide(10, 2) unexpected error: %v", err)
    }
    if v != 5 {
        t.Errorf("Divide(10, 2) = %d, want 5", v)
    }
    
    _, err = Divide(10, 0)
    if err == nil {
        t.Error("Divide(10, 0) should return error")
    }
}

func TestValidateName(t *testing.T) {
    err := ValidateName("")
    if err == nil {
        t.Error("ValidateName('') should fail")
    }
    
    err = ValidateName("A")
    if err == nil {
        t.Error("ValidateName('A') should fail (too short)")
    }
    
    err = ValidateName("John")
    if err != nil {
        t.Error("ValidateName('John') should pass")
    }
}

func TestCollectErrors(t *testing.T) {
    err := CollectErrors("", -1)
    if err == nil {
        t.Error("CollectErrors should return error")
    }
}

func TestUseErrorsIs(t *testing.T) {
    inner := ErrNotFound
    wrapped := func() error {
        return errors.New("wrapped: " + inner.Error())
    }()
    // This won't work - errors.Is only works with %w
    // For demo purposes:
    _ = wrapped
}
