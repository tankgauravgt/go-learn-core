package problems

// Loop Forms - Classic, While, Infinite
// All three should compute the same result: sum of 1 to 100

// Classic for loop
func SumClassic() int {
    sum := 0
    // Your code here
    for i := 1; i <= 100; i++ {
        sum += i
    }
    return sum
}

// While-style (no init, no post)
func SumWhile() int {
    sum := 0
    i := 1
    // Your code here - use only: for condition { }
    for i <= 100 {
        sum += i
        i++
    }
    return sum
}

// Infinite loop with break
func SumInfinite() int {
    sum := 0
    i := 1
    // Your code here - use: for { if condition { break } }
    for {
        if i > 100 {
            break
        }
        sum += i
        i++
    }
    return sum
}

// All three should return 5050
