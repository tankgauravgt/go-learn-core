package solutions

func SumOfSquares(n int) int {
    sum := 0
    for i := 1; i <= n; i++ {
        sum += i * i
    }
    return sum
}

func SumOfSquaresFormula(n int) int {
    return n * (n + 1) * (2*n + 1) / 6
}
