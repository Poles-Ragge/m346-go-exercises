package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func convertCelsiusToFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func convertFahrenheitToCelsius(fahrenheit float64) float64 {
	return (fahrenheit - 32) * 5 / 9
}

func main() {
	url := "http://127.0.0.1:8000/"
	r, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "GET %s: %v", url, err)
		os.Exit(1)
	}
	defer r.Body.Close()
	io.Copy(os.Stdout, r.Body)

}
