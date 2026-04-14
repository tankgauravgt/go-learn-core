package problems

import "testing"

func TestParseInt(t *testing.T) {
    v, err := ParseInt("42")
    if err != nil || v != 42 {
        t.Errorf("ParseInt(\"42\") = %d, %v; want 42, nil", v, err)
    }
    _, err = ParseInt("not a number")
    if err == nil {
        t.Error("ParseInt should return error for invalid input")
    }
}

func TestMinMaxThree(t *testing.T) {
    min, max := MinMaxThree(3, 1, 5)
    if min != 1 || max != 5 {
        t.Errorf("MinMaxThree(3,1,5) = %d, %d; want 1, 5", min, max)
    }
    min, max = MinMaxThree(-5, 0, 5)
    if min != -5 || max != 5 {
        t.Errorf("MinMaxThree(-5,0,5) = %d, %d; want -5, 5", min, max)
    }
}

func TestSum(t *testing.T) {
    if Sum(1, 2, 3) != 6 {
        t.Error("Sum(1,2,3) failed")
    }
    if Sum() != 0 {
        t.Error("Sum() failed")
    }
}

func TestAverage(t *testing.T) {
    if Average(2, 4, 6) != 4 {
        t.Error("Average(2,4,6) failed")
    }
    if Average() != 0 {
        t.Error("Average() should return 0 for empty")
    }
}

func TestApplyTwice(t *testing.T) {
    double := func(x int) int { return x * 2 }
    if ApplyTwice(double, 3) != 12 {
        t.Error("ApplyTwice(double, 3) failed")
    }
}

func TestCounter(t *testing.T) {
    c1 := Counter()
    c2 := Counter()
    if c1() != 1 || c1() != 2 || c1() != 3 {
        t.Error("Counter c1 failed")
    }
    if c2() != 1 || c2() != 2 { // c2 is independent
        t.Error("Counter c2 failed")
    }
}

func TestFibMemo(t *testing.T) {
    fib := FibMemo()
    tests := []struct {
        n, want int
    }{
        {0, 0},
        {1, 1},
        {2, 1},
        {3, 2},
        {10, 55},
    }
    for _, tt := range tests {
        if got := fib(tt.n); got != tt.want {
            t.Errorf("FibMemo()[%d] = %d, want %d", tt.n, got, tt.want)
        }
    }
}

func TestAdd(t *testing.T) {
    add5 := Add(5)
    if add5(3) != 8 {
        t.Error("Add(5)(3) failed")
    }
}

func TestMin(t *testing.T) {
    if Min(3, 1, 5) != 1 {
        t.Error("Min(3,1,5) failed")
    }
    if Min() != 0 {
        t.Error("Min() should return 0")
    }
}

func TestMax(t *testing.T) {
    if Max(3, 1, 5) != 5 {
        t.Error("Max(3,1,5) failed")
    }
}
