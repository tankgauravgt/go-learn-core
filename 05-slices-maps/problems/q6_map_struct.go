package problems

import "fmt"

// Person type for phonebook
type Person struct {
    Name  string
    Phone string
}

// Phonebook using map
type Phonebook struct {
    entries map[string]Person
}

// NewPhonebook creates a new phonebook
func NewPhonebook() *Phonebook {
    return &Phonebook{
        entries: make(map[string]Person),
    }
}

// Add a person to phonebook
func (p *Phonebook) Add(name, phone string) {
    p.entries[name] = Person{Name: name, Phone: phone}
}

// Get person's phone
func (p *Phonebook) Get(name string) (string, bool) {
    person, ok := p.entries[name]
    if !ok {
        return "", false
    }
    return person.Phone, true
}

// Delete a person
func (p *Phonebook) Delete(name string) {
    delete(p.entries, name)
}

// List all entries
func (p *Phonebook) List() map[string]Person {
    return p.entries
}

func PhonebookDemo() {
    pb := NewPhonebook()
    pb.Add("Alice", "123-456")
    pb.Add("Bob", "789-012")
    
    phone, ok := pb.Get("Alice")
    fmt.Printf("Alice: %s, found: %v\n", phone, ok)
    
    pb.Delete("Bob")
    _ = pb.List()
}
