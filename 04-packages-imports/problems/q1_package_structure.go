package problems

// Package Structure - Visibility
// Files in the same package share everything

// PublicVar is exported (capitalized)
const PublicVar = 42

// privateVar is unexported (lowercase)
const privateVar = 100

// PublicFunction is exported
func PublicFunction() int {
    return privateVar // Can access privateVar within package
}

// privateFunction is unexported
func privateFunction() int {
    return PublicVar // Can access PublicVar within package
}

// Uncomment and try from a different file in the same package:
// func AccessPrivate() int {
//     return privateVar // OK - same package
// }

// But from a different package:
// import "go-learn-core/04-packages-imports/problems"
// problems.privateVar // ERROR - not exported
