package problems

import "fmt"

// Import Styles Demo
// This file demonstrates different import styles

func ImportStylesDemo() string {
    result := ""
    
    // Individual imports
    import (
        "strings"
        "bytes"
    )
    _ = strings.ToLower("HELLO")
    _ = bytes.NewBuffer([]byte{})
    
    // When uncommented, shows how aliased imports work:
    // import (
    //     str "strings"  // alias
    //     _ "net/http/pprof"  // blank - side effect only
    //     . "fmt"  // dot - names exported directly into namespace
    // )
    
    // Dot import example (don't do this in real code!):
    // After: import . "fmt"
    // Println("hello") instead of fmt.Println("hello")
    
    result += "Imported successfully\n"
    fmt.Println(result) // Using fmt with normal import
    
    return result
}
