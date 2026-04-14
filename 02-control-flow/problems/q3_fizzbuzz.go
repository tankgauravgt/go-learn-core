package problems

import "strconv"

// FizzBuzz - Classic and Variations

// Q3a: Classic FizzBuzz - print 1 to n
// Divisible by 3 -> "Fizz"
// Divisible by 5 -> "Buzz"  
// Divisible by both -> "FizzBuzz"
// Otherwise -> the number as string
func ClassicFizzBuzz(n int) []string {
    result := make([]string, 0, n)
    // Your code here
    for i := 1; i <= n; i++ {
        switch {
        case i%15 == 0:
            result = append(result, "FizzBuzz")
        case i%3 == 0:
            result = append(result, "Fizz")
        case i%5 == 0:
            result = append(result, "Buzz")
        default:
            result = append(result, strconv.Itoa(i))
        }
    }
    return result
}

// Q3b: Generic FizzBuzz - handles arbitrary fizz/buzz values
// fizzWord is what to say for div1, buzzWord is what to say for div2
// Example: GenericFizzBuzz(15, "Fezz", "Bazz")
// Divisible by 3 -> "Fezz"
// Divisible by 5 -> "Bazz"
// Divisible by both -> "FezzBazz"
func GenericFizzBuzz(n int, div1 int, div2 int, fizzWord, buzzWord string) []string {
    result := make([]string, 0, n)
    // Your code here
    for i := 1; i <= n; i++ {
        if i%div1 == 0 && i%div2 == 0 {
            result = append(result, fizzWord+buzzWord)
        } else if i%div1 == 0 {
            result = append(result, fizzWord)
        } else if i%div2 == 0 {
            result = append(result, buzzWord)
        } else {
            result = append(result, strconv.Itoa(i))
        }
    }
    return result
}
