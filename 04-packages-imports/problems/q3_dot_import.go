package problems

// Dot Import Gotcha
// Dot imports pollute the namespace and can cause confusion

// If we did: import . "fmt"
// Then both Println and fmt.Println would work
// But if another package also exports Println, which one do you get?

// Example conflict:
// import . "strings"
// func Println() {} // This would shadow fmt.Println!

// Without dot import:
func Println(s string) {
    // Our own Println
    // This coexists peacefully with fmt.Println
}

func DemonstrateNoConflict() {
    Println("Our Println")     // Our function
    // fmt.Println("fmt.Println") // Would need fmt. prefix
}
