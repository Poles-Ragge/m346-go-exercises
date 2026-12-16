package main

import "fmt"

func convertCelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func convertFahrenheitToCelsius(fahrenheit float64) float64 {
	return (fahrenheit - 32) * 5 / 9
}

func main() {
	// Celsius zu Fahrenheit
	fmt.Println(convertCelsiusToFahrenheit(0))   // 32 Fahrenheit
	fmt.Println(convertCelsiusToFahrenheit(20))  // 68 Fahhrenheit
	fmt.Println(convertCelsiusToFahrenheit(100)) // 212 Fahrenheit

	// Fahrenheit zurück zu Celsius
	fmt.Println(convertFahrenheitToCelsius(32))  // 0 c°
	fmt.Println(convertFahrenheitToCelsius(68))  // 20 c°
	fmt.Println(convertFahrenheitToCelsius(212)) // 100 c°
}
