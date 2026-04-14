package problems

// Named Return Values - return min and max of three numbers
func MinMaxThree(a, b, c int) (min, max int) {
    // Your code here
    min = a
    max = a
    
    if b < min {
        min = b
    }
    if b > max {
        max = b
    }
    if c < min {
        min = c
    }
    if c > max {
        max = c
    }
    
    return // naked return - returns min and max
}
