package solutions

import "strconv"

func ClassicFizzBuzz(n int) []string {
    result := make([]string, 0, n)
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

func GenericFizzBuzz(n int, div1 int, div2 int, fizzWord, buzzWord string) []string {
    result := make([]string, 0, n)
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
