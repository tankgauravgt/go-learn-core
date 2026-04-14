package problems

import "errors"

// Sentinel errors
var ErrNotFound = errors.New("not found")
var ErrInvalidInput = errors.New("invalid input")

// Find looks up a value (simulated)
func Find(key string) (string, error) {
    if key == "missing" {
        return "", ErrNotFound
    }
    if key == "" {
        return "", ErrInvalidInput
    }
    return "found: " + key, nil
}

// UseErrorsIs checks wrapped errors
func UseErrorsIs(err error) bool {
    // errors.Is traverses wrapped errors
    return errors.Is(err, ErrNotFound)
}
