package problems

// Define Celsius and Fahrenheit as DISTINCT types (not aliases!)
// This is critical - type别名 vs type定义 is a key distinction

type Celsius float64
type Fahrenheit float64

// ToCelsius converts Fahrenheit to Celsius
// Formula: (F - 32) * 5/9 = C
func ToCelsius(f Fahrenheit) Celsius {
    return Celsius((float64(f) - 32) * 5 / 9)
}

// ToFahrenheit converts Celsius to Fahrenheit
// Formula: C * 9/5 + 32 = F
func ToFahrenheit(c Celsius) Fahrenheit {
    return Fahrenheit(float64(c)*9/5 + 32)
}
