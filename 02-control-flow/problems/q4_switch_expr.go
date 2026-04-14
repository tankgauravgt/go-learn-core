package problems

import "errors"

// Switch Expression - Convert digit to word
func DigitToWord(digit int) (string, error) {
    // Your code here - use switch expression
    switch digit {
    case 0:
        return "zero", nil
    case 1:
        return "one", nil
    case 2:
        return "two", nil
    case 3:
        return "three", nil
    case 4:
        return "four", nil
    case 5:
        return "five", nil
    case 6:
        return "six", nil
    case 7:
        return "seven", nil
    case 8:
        return "eight", nil
    case 9:
        return "nine", nil
    default:
        return "", errors.New("invalid digit")
    }
}
