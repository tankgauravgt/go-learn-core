package problems

import "errors"
import "testing"

// Validate validates input and returns error
func Validate(age int) error {
    if age < 0 {
        return errors.New("age cannot be negative")
    }
    if age > 150 {
        return errors.New("age is too large")
    }
    return nil
}

func TestValidate(t *testing.T) {
    tests := []struct {
        name    string
        age     int
        wantErr bool
    }{
        {"valid", 25, false},
        {"negative", -1, true},
        {"too large", 200, true},
        {"zero", 0, false},
        {"boundary", 150, false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := Validate(tt.age)
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate(%d) error = %v, wantErr %v", tt.age, err, tt.wantErr)
            }
        })
    }
}
