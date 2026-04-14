package problems

import "fmt"

// Stringer interface (like fmt.Stringer)
type Stringer interface {
    String() string
}

// Person implements Stringer
type Person struct {
    Name string
}

func (p Person) String() string {
    return "Person: " + p.Name
}

// Animal implements Stringer
type Animal struct {
    Species string
}

func (a Animal) String() string {
    return "Animal: " + a.Species
}

// PrintAll prints all stringers
func PrintAll(s []Stringer) {
    for _, item := range s {
        fmt.Println(item.String())
    }
}
