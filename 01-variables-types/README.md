# Module 01: Variables & Types

## What You'll Learn

### Variable Declarations

Go has multiple ways to declare variables:

```go
var x int              // Zero value initialization
var x int = 10        // With initial value
var x = 10             // Type inferred
x := 10                // Short declaration (func scope only)
```

**Key insight:** `:=` is for new variables in a scope. `=` is for assignment to existing.

### Zero Values

Every type has a zero value — no uninitialized variables in Go:

| Type | Zero Value |
|------|------------|
| int | 0 |
| float64 | 0.0 |
| bool | false |
| string | "" |
| pointer/slice/channel/interface/map | nil |

### Type Inference

When you don't specify a type, Go infers from the right-hand side:

```go
var x = 10        // int
var x = 10.0      // float64
var x = "hello"   // string
var x = 'a'       // rune (int32)
var x := 'a'      // rune, not int
```

### Constants & iota

Constants are evaluated at compile time:

```go
const Pi = 3.14159
const (
    Sunday = iota  // 0
    Monday        // 1
    Tuesday       // 2
    ...
)
```

**iota gotcha:** It resets to 0 in each const block and increments per line:

```go
const (
    A = iota  // 0
    B        // 1
    C = 5    // 5 (explicit)
    D        // 5 (continues from last explicit)
    E = iota // 4 (iota still increments even when not used)
)
```

### Named Types

You can define your own types:

```go
type Age int
type Celsius float64
```

### Conversions vs Type Aliases

```go
type Age int      // new type (not alias)
type AgeAlias = int  // alias (identical)

var a Age = 20
var b AgeAlias = 20
var c int = int(a)  // explicit conversion needed
var d = int(b)      // also works, b is just int
```

## Problems

### Q1: Zero Value Detective
**File:** `problems/q1_zero_values.go`

Explain (in comments) what each variable's value and address will be:

```go
package problems

// What are the values and addresses of these variables?
// Write your answers as comments next to each variable.

var (
    a int
    b string
    c bool
    d float64
    e []int
    f map[string]int
)

func main() {
    g := 0
    h := ""
    i := false
    j := 0.0
    // What happens if you try to print e, f, g, h, i, j directly?
}
```

### Q2: Type Inference Explorer
**File:** `problems/q2_type_inference.go`

Write a function that prints the inferred type of each value:

```go
package problems

import "fmt"

func PrintInferredTypes() {
    values := []interface{}{
        42,
        42.0,
        42.0 + 0.0i,
        "hello",
        'a',
        true,
        []int{1, 2, 3},
        map[string]int{"a": 1},
    }
    // Use fmt.Printf with %T to print each type
    // Your code here
}
```

### Q3: Iota Mastery
**File:** `problems/q3_iota_math.go`

Complete the function to return the correct values:

```go
package problems

const (
    // Using iota, create these groups:
    // 1. KB, MB, GB, TB (powers of 1024)
    // 2. Seq1=1, Seq2=2, Seq3=3 (sequential numbers starting at 1)
    // 3. Blank, Skip, Blank, Continue (blank identifier on line 2)
)

func GetConstants() (kb, mb, gb, tb int, seq1, seq2, seq3 int) {
    // Return the values here
    return
}
```

### Q4: Custom Type Temperature Converter
**File:** `problems/q4_temperature.go`

```go
package problems

// Define Celsius and Fahrenheit as distinct types
// (not aliases!)

// Write a function ToCelsius(f Fahrenheit) Celsius that converts
// Write a function ToFahrenheit(c Celsius) Fahrenheit that converts
// The formula: (F - 32) * 5/9 = C

func ToCelsius(f Fahrenheit) Celsius {
    // Your code here
}

func ToFahrenheit(c Celsius) Fahrenheit {
    // Your code here
}
```

### Q5: Swapping Without Temp
**File:** `problems/q5_swap.go`

```go
package problems

// Swap exchanges the values of two variables
// WITHOUT using a temporary variable
// Challenge: can you do it in one line?

func Swap(a *int, b *int) {
    // Your code here
}
```

### Q6: Multiple Declaration Forms
**File:** `problems/q6_declaration_forms.go`

```go
package problems

// Write all 4 forms of variable declaration
// 1. Standalone var with type
// 2. Standalone var with initial value
// 3. Standalone var with type and initial value
// 4. Short declaration

// Each should declare a variable named "value" holding 42
// They must all have the same underlying type: int

func DeclareAll() (int, int, int, int) {
    // Your code here
    // Return all four values
    return
}
```

### Q7: Unused Variables & Short Declaration
**File:** `problems/q7_unused_check.go`

```go
package problems

import "errors"

// This function has a bug - it won't compile!
// Fix it WITHOUT removing any functionality.
// There are multiple ways to fix this.

func FindError() error {
    err := errors.New("found an error")
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    return err
}
```

### Q8: Constant Expression Evaluator
**File:** `problems/q8_const_expressions.go`

```go
package problems

// Why does this work? (Think: compile-time evaluation)
const X = 1
const Y = 2
const Z = X + Y  // What is Z?

// Why does this fail?
// const A = math.Sqrt(4)  // Uncomment to see error

// Write a function that demonstrates why this fails:
// const B = time.Now().Unix()  // Why can't this be const?
```

## Test Cases

Tests for Q4 (temperature):

```go
package problems

import "testing"

func TestToCelsius(t *testing.T) {
    tests := []struct {
        f   Fahrenheit
        want Celsius
    }{
        {32, 0},
        {212, 100},
        {0, -17.777777777777778}, // approximately
    }
    for _, tt := range tests {
        got := ToCelsius(tt.f)
        if got != tt.want {
            t.Errorf("ToCelsius(%v) = %v, want %v", tt.f, got, tt.want)
        }
    }
}

func TestToFahrenheit(t *testing.T) {
    tests := []struct {
        c   Celsius
        want Fahrenheit
    }{
        {0, 32},
        {100, 212},
        {-40, -40}, // special case!
    }
    for _, tt := range tests {
        got := ToFahrenheit(tt.c)
        if got != tt.want {
            t.Errorf("ToFahrenheit(%v) = %v, want %v", tt.c, got, tt.want)
        }
    }
}
```

## Further Reading

- [Go: Type Declarations vs Type Aliases](https://go.dev/blog/why-generics)
- [Effective Go: Variables](https://go.dev/doc/effective_go#variables)
- [The Zero Value of Maps and Slices](https://go.dev/blog/slices)
