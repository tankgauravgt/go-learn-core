package problems

// Struct Comparison - when are they equal?
func StructComparison() {
    type Point struct {
        X, Y int
    }
    
    // Comparable if all fields are comparable
    p1 := Point{1, 2}
    p2 := Point{1, 2}
    p3 := Point{1, 3}
    
    _ = p1 == p2 // true - same values
    _ = p1 == p3 // false - different values
    
    // NOT comparable if contains slices, maps, functions
    // type Bad struct {
    //     X int
    //     Y []int // ERROR: slice not comparable
    // }
}
