# Module 07: Interfaces

## What You'll Learn

### Interface Declaration

```go
type Writer interface {
    Write([]byte) (int, error)
}
```

### Satisfying an Interface

If a type has all the methods of an interface, it satisfies the interface:

```go
type Person struct {
    Name string
}

func (p Person) Write(data []byte) (int, error) {
    return len(data), nil
}

// Person satisfies Writer!
```

No explicit declaration needed!

### Empty Interface

```go
var v interface{} = 42  // can hold any value
```

### Type Assertions

```go
var i interface{} = "hello"
s := i.(string)  // type assertion - returns value
s, ok := i.(string)  // safe type assertion
n, ok := i.(int)  // ok = false
```

### Type Switch

```go
switch v := i.(type) {
case int:
    fmt.Printf("int: %d\n", v)
case string:
    fmt.Printf("string: %s\n", v)
default:
    fmt.Printf("unknown: %T\n", v)
}
```

### Error Interface

```go
type error interface {
    Error() string
}
```

Go's standard error pattern.

### Interface Best Practices

1. Keep interfaces small
2. Accept interfaces, return structs (Hillel Wayne's rule)
3. Don't export interfaces for the sake of it
4. `io.Reader`, `io.Writer`, `io.Closer` — small, focused

## Problems (10 Questions)

### Q1: Basic Interface
**File:** `problems/q1_basic_interface.go`

Define a Stringer interface with String() method. Implement it for multiple types.

### Q2: Error Interface
**File:** `problems/q2_error_interface.go`

Create custom error types with additional context.

### Q3: Type Assertion
**File:** `problems/q3_type_assertion.go`

Practice type assertions with and without the ok idiom.

### Q4: Type Switch
**File:** `problems/q4_type_switch.go`

Use type switch to handle multiple types.

### Q5: Empty Interface
**File:** `problems/q5_empty_interface.go`

Store different types in a slice of interface{} and retrieve them.

### Q6: Interface Composition
**File:** `problems/q6_interface_composition.go`

Compose interfaces from smaller ones.

### Q7: Nil Interface
**File:** `problems/q7_nil_interface.go`

What happens when an interface holds nil? What about a nil pointer to a concrete type?

### Q8: Sort Interface
**File:** `problems/q8_sort_interface.go`

Implement sort.Interface for a custom type.

### Q9: Reader Interface
**File:** `problems/q9_reader_interface.go`

Implement io.Reader that reads from a string.

### Q10: Interface vs Concrete
**File:** `problems/q10_interface_gotcha.go`

Demonstrate: can interface variable hold nil? Can method be called on nil?

## Test Cases

```go
func TestStringer(t *testing.T) {
    p := Person{Name: "Alice"}
    var s fmt.Stringer = p
    if s.String() != "Alice" {
        t.Error("Stringer failed")
    }
}
```
