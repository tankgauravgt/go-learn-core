package problems

// Rectangle - basic struct
type Rectangle struct {
    Width  float64
    Height float64
}

// Area returns the area of rectangle
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

// Perimeter returns the perimeter
func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}
