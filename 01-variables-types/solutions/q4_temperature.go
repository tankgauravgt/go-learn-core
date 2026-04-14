package solutions

// Temperature converter solutions
// Key insight: Celsius and Fahrenheit are DISTINCT types, not aliases.
// This means you CAN'T assign a float64 to a Celsius without conversion.

type Celsius float64
type Fahrenheit float64

func ToCelsius(f Fahrenheit) Celsius {
    return Celsius((float64(f) - 32) * 5 / 9)
}

func ToFahrenheit(c Celsius) Fahrenheit {
    return Fahrenheit(float64(c)*9/5 + 32)
}

// If we had used type aliases:
// type Celsius = float64  <-- THIS IS AN ALIAS, not a new type!
// Then Celsius and float64 would be the SAME type, not different types.
// The conversions would still work but the types would be interchangeable.
