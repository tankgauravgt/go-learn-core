package problems

import "errors"

// Labeled Break - Exit nested loops from switch
// Find a valid number in a 2D grid, return (i, j) or error

func FindValidLabeled(grid [][]int) (int, int, error) {
    var err = errors.New("no valid number found")
    
outer:
    for i, row := range grid {
        for j, val := range row {
            switch {
            case val < 0:
                continue // skip negative
            case val == 0:
                break outer // found zero, exit everything
            case val > 100:
                continue outer // skip large values, move to next row
            default:
                return i, j, nil // found a valid positive number <= 100
            }
        }
    }
    
    return -1, -1, err
}
