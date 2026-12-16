package main

import (
	"net/http"
)

func convertCelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func convertFahrenheitToCelsius(fahrenheit float64) float64 {
	return (fahrenheit - 32) * 5 / 9
}

func convertCelsiusToKelvin(celsius float64) float64 {
	return celsius + 273.15
}

func convertKelvinToCelsius(kelvin float64) float64 {
	return kelvin - 273.15
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, HTTP!\n"))
}

func main() {
	http.HandleFunc("/", handleHello)
	http.ListenAndServe("127.0.0.1:8000", nil)
}
