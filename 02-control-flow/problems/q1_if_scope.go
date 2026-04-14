package problems

import "errors"

// If with Statement Scope
// Demonstrate that the variable declared in if statement is ONLY visible within the if block

func DemonstrateScope() error {
    // This should NOT compile if uncommented:
    // fmt.Println(x) // Error: undefined x
    
    if x := doSomething(); x > 0 {
        // x IS visible here
        return errors.New("positive")
    } else if x := doSomethingElse(); x > 0 {
        // Different x! Each x is scoped to its if/else branch
        return errors.New("x is different here")
    } else {
        // And another x in the else block
        _ = x
    }
    
    // This should NOT compile:
    // fmt.Println(x) // Error: undefined x
    
    return nil
}

func doSomething() int { return 1 }
func doSomethingElse() int { return -1 }
