package problems

import "testing"

func TestSumClassic(t *testing.T) {
    if SumClassic() != 5050 {
        t.Error("SumClassic() failed")
    }
}

func TestSumWhile(t *testing.T) {
    if SumWhile() != 5050 {
        t.Error("SumWhile() failed")
    }
}

func TestSumInfinite(t *testing.T) {
    if SumInfinite() != 5050 {
        t.Error("SumInfinite() failed")
    }
}

func TestDigitToWord(t *testing.T) {
    tests := []struct {
        digit int
        want  string
        ok    bool
    }{
        {0, "zero", true},
        {5, "five", true},
        {9, "nine", true},
        {10, "", false},
        {-1, "", false},
    }
    for _, tt := range tests {
        got, err := DigitToWord(tt.digit)
        if tt.ok && (err != nil || got != tt.want) {
            t.Errorf("DigitToWord(%d) = %v, %v; want %v, nil", tt.digit, got, err, tt.want)
        }
    }
}

func TestFirstDivisible(t *testing.T) {
    if got := FirstDivisible(); got != 182 {
        t.Errorf("FirstDivisible() = %d, want 182", got)
    }
}

func TestSumOfSquares(t *testing.T) {
    if SumOfSquares(3) != 14 {
        t.Error("SumOfSquares(3) failed")
    }
    if SumOfSquares(10) != 385 {
        t.Error("SumOfSquares(10) failed")
    }
}

func TestClassicFizzBuzz(t *testing.T) {
    result := ClassicFizzBuzz(15)
    if len(result) != 15 {
        t.Errorf("ClassicFizzBuzz(15) returned %d elements", len(result))
    }
    if result[0] != "1" || result[2] != "Fizz" || result[4] != "Buzz" || result[14] != "FizzBuzz" {
        t.Errorf("ClassicFizzBuzz(15) = %v, unexpected values", result)
    }
}

func TestStateMachine(t *testing.T) {
    tests := []struct {
        x    int
        want string
        ok   bool
    }{
        {5, "END", true},
        {0, "END", true},
        {-1, "ERROR", false},
    }
    for _, tt := range tests {
        got, err := StateMachine(tt.x)
        if got != tt.want {
            t.Errorf("StateMachine(%d) = %v, want %v", tt.x, got, tt.want)
        }
        if tt.ok && err != nil {
            t.Errorf("StateMachine(%d) returned error: %v", tt.x, err)
        }
    }
}
