package problems

import "fmt"

// Person - base type
type Person struct {
    Name string
}

// Greet - method on Person
func (p Person) Greet() string {
    return "Hello, I'm " + p.Name
}

// Employee - embeds Person (not inherits!)
type Employee struct {
    Person  // embedded - fields/methods are promoted
    Title string
}

// GreetOverride - Employee can override promoted methods
func (e Employee) Greet() string {
    return fmt.Sprintf("Hi, I'm %s, %s", e.Name, e.Title)
}

// EmbeddingDemo shows field promotion
func EmbeddingDemo() {
    e := Employee{
        Person: Person{Name: "Alice"},
        Title:  "Engineer",
    }
    
    // Name is promoted from Person
    fmt.Println(e.Name)        // "Alice" - promoted
    fmt.Println(e.Person.Name) // "Alice" - explicit
    
    // Greet is also promoted but we overrode it
    fmt.Println(e.Greet())        // "Hi, I'm Alice, Engineer"
    fmt.Println(e.Person.Greet()) // "Hello, I'm Alice"
}
