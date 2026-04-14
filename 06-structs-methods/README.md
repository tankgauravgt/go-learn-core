# Module 06: Structs & Methods

## What You'll Learn

### Struct Declaration

```go
type Person struct {
    Name string
    Age  int
    Email string
}
```

### Struct Literals

```go
// Named field
p := Person{Name: "Alice", Age: 30}

// Positional (brittle - avoid if struct changes)
p := Person{"Alice", 30}

// Zero value
var p Person // p.Name == "", p.Age == 0
```

### Methods

Go is not OOP, but has methods:

```go
func (p Person) Greet() string {
    return "Hello, " + p.Name
}

func (p *Person) SetAge(age int) {
    p.Age = age  // pointer receiver - modifies struct!
}
```

### Value vs Pointer Receiver

- **Value receiver:** Gets a copy. Can't modify original.
- **Pointer receiver:** Gets pointer. Can modify original.

**Rule of thumb:** If method modifies the struct, use pointer receiver. Otherwise, either works.

### Embedding (Not Inheritance!)

```go
type Animal struct {
    Name string
}

type Dog struct {
    Animal  // embedded - promotes fields
    Breed string
}

d := Dog{}
d.Name = "Buddy"  // promoted from Animal
d.Animal.Name = "Buddy"  // also works
```

### Tags

Struct fields can have tags:

```go
type Person struct {
    Name string `json:"name" db:"person_name"`
    Age  int    `json:"age"`
}
```

## Problems (8 Questions)

### Q1: Struct Basics
**File:** `problems/q1_struct_basics.go`

Create a Rectangle struct with Width and Height. Add methods for Area() and Perimeter().

### Q2: Pointer Receiver
**File:** `problems/q2_pointer_receiver.go`

Create a Counter struct. Add Increment() and Reset() methods using pointer receiver.

### Q3: Embedded Struct
**File:** `problems/q3_embedding.go`

Create Employee with embedded Person. Show field promotion and method promotion.

### Q4: Struct Comparison
**File:** `problems/q4_struct_comparison.go`

Compare structs. When are two structs equal? What if they contain slices?

### Q5: Struct with Slice
**File:** `problems/q5_struct_with_slice.go`

Create a Stack struct using a slice internally. Push, Pop, IsEmpty, Size.

### Q6: Struct Tags
**File:** `problems/q6_struct_tags.go`

Create a Person with json tags. Use reflection to read the tags.

### Q7: Anonymous Struct
**File:** `problems/q7_anonymous_struct.go`

Create and use an anonymous struct. When is this useful?

### Q8: Method Value and Expression
**File:** `problems/q8_method_expr.go`

Demonstrate method values and method expressions.

## Test Cases

```go
func TestRectangle(t *testing.T) {
    r := Rectangle{Width: 10, Height: 5}
    if r.Area() != 50 {
        t.Error("Area failed")
    }
    if r.Perimeter() != 30 {
        t.Error("Perimeter failed")
    }
}
```
