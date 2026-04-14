package problems

import "fmt"

// Error in goroutine - channel pattern
func GoroutineError() error {
    errCh := make(chan error, 1)
    
    go func() {
        // Do work that might fail
        errCh <- doWork()
    }()
    
    // Wait for result
    select {
    case err := <-errCh:
        return err
    }
}

func doWork() error {
    return nil // placeholder
}

// Use a struct to pass result and error together
type Result struct {
    Value string
    Err   error
}

func GoroutineResult() Result {
    resultCh := make(chan Result, 1)
    
    go func() {
        resultCh <- Result{Value: "done", Err: nil}
    }()
    
    return <-resultCh
}
