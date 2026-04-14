package solutions

import "errors"

// FindError - multiple ways to fix!

// Fix 1: Use the values (return sum too)
func FindError1() error {
    err := errors.New("found an error")
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    // Now sum is used
    if sum != 45 {
        return errors.New("sum should be 45")
    }
    return err
}

// Fix 2: Use underscore to discard
func FindError2() error {
    err := errors.New("found an error")
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    _ = sum // discard
    return err
}

// Fix 3: Remove the unused variable entirely
func FindError3() error {
    err := errors.New("found an error")
    for i := 0; i < 10; i++ {
        _ = i // if we don't use i either...
    }
    return err
}

// Fix 4: Combine into a single expression if possible
func FindError4() (int, error) {
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    return sum, errors.New("found an error")
}

// Why does Go require this?
// Answer: It prevents bugs from forgotten assignments.
// In other languages, an unused variable is silently ignored.
// In Go, it's a compile error - you must be intentional.
