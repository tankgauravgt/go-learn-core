package problems

import "strings"
import "testing"

// String concatenation benchmarks

// ConcatPlus - using + operator
func ConcatPlus() string {
    s := ""
    for i := 0; i < 100; i++ {
        s += "a"
    }
    return s
}

// ConcatJoin - using strings.Join
func ConcatJoin() string {
    parts := make([]string, 100)
    for i := 0; i < 100; i++ {
        parts[i] = "a"
    }
    return strings.Join(parts, "")
}

// ConcatBuilder - using strings.Builder
func ConcatBuilder() string {
    var b strings.Builder
    for i := 0; i < 100; i++ {
        b.WriteString("a")
    }
    return b.String()
}

func BenchmarkConcatPlus(b *testing.B) {
    for i := 0; i < b.N; i++ {
        ConcatPlus()
    }
}

func BenchmarkConcatJoin(b *testing.B) {
    for i := 0; i < b.N; i++ {
        ConcatJoin()
    }
}

func BenchmarkConcatBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        ConcatBuilder()
    }
}
