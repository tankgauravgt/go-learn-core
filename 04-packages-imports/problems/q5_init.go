package problems

import "fmt"

// init() runs before main()
// Multiple init()s in same package run in file order

var initialized bool

func init() {
    // This runs when package is imported
    initialized = true
    fmt.Println("Package problems (04) initialized")
}

// IsInitialized returns the init state
func IsInitialized() bool {
    return initialized
}

// Multiple init functions (one per file, run in declaration order):
// File1: init() runs first
// File2: init() runs second
