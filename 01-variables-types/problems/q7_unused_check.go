package problems

import "errors"

// FindError - This function has a bug!
// It won't compile because of unused variables.
// Fix it WITHOUT removing any functionality.
// There are MULTIPLE ways to fix this - try to find them all.

func FindError() error {
    err := errors.New("found an error")
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    return err
}

// Fix 1: Use the underscore to discard unwanted values
// Fix 2: Return the sum (make sum useful)
// Fix 3: Use sum in some way
// Fix 4: Just remove sum entirely if not needed

// Bonus: Why does Go require this? What does it prevent?
