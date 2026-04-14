package problems

// Break and Continue - Find first number divisible by both 7 and 13, greater than 100
func FirstDivisible() int {
    // Your code here
    for i := 101; ; i++ {
        if i%7 == 0 && i%13 == 0 {
            return i
        }
    }
}

// Alternative using nested loops with break/continue
func FirstDivisibleNested() int {
    // Find first n > 100 where n%7==0 and n%13==0
    for i := 101; ; i++ {
        found := true
        for j := 2; j <= 13; j++ {
            if j == 7 || j == 13 {
                if i%j != 0 {
                    found = false
                    break
                }
            }
        }
        if found {
            return i
        }
    }
}
