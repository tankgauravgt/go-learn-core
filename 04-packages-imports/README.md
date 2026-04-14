# Module 04: Packages & Imports

## What You'll Learn

### Package Declaration

Every Go file starts with a package declaration:

```go
package main  // executable
package foo  // library/utility
```

**Convention:** Directory name = package name for libraries. For `package main`, directory name can be anything.

### Import

```go
import "fmt"
import "strings"

import (
    "fmt"
    "strings"
    "errors"
)
```

### Visibility Rules

Go uses **capitalization** to determine visibility (exported vs unexported):

```go
package foo

var PublicVar = 1    // exported - visible outside package
var privateVar = 2   // unexported - only visible within package

func PublicFunc() {}    // exported
func privateFunc() {}  // unexported
```

### Dot Imports

Rarely used, but available:

```go
import . "fmt"

Println("hello") // no need for fmt.
```

**Warning:** Makes code harder to understand. Avoid in production.

### init() Function

Each package can have an `init()` function that runs before `main()`:

```go
func init() {
    // setup code
}
```

Multiple init functions run in declaration order (file order within package).

### Blank Identifier

When you need a package for its side effects (like `init()`) but don't use any symbols:

```go
import _ "net/http/pprof"
```

## Problems

### Q1: Package Structure
**File:** `problems/q1_package_structure.go`

Create a small package that exports one function and one variable. Demonstrate visibility.

### Q2: Import Styles
**File:** `problems/q2_import_styles.go`

Show all three import styles: individual, grouped, and aliased.

### Q3: Dot Import Gotcha
**File:** `problems/q3_dot_import.go`

Show why dot imports can cause confusion (name collisions).

### Q4: Blank Import
**File:** `problems/q4_blank_import.go`

Explain when you'd use blank import with an example.

### Q5: init() Function
**File:** `problems/q5_init.go`

Create a package with init() that sets up some state. Demonstrate that init runs.

### Q6: Circular Dependency
**File:** `problems/q6_circular.go`

Explain (not implement!) why circular dependencies are not allowed in Go. Draw the import graph.

## Test Cases

```go
package problems

import "testing"

func TestPublicPrivate(t *testing.T) {
    // PublicFunction should return 42
    // privateFunction is not accessible from here
    if PublicFunction() != 42 {
        t.Error("PublicFunction failed")
    }
    if PublicVar != 1 {
        t.Error("PublicVar failed")
    }
}
```
