package main

import (
	"fmt"
	"net/http"
	"strconv"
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

func convertTemperature(temp float64, from string, to string) (float64, bool) {
	var celsius float64

	switch from {
	case "C":
		celsius = temp
	case "F":
		celsius = convertFahrenheitToCelsius(temp)
	case "K":
		celsius = convertKelvinToCelsius(temp)
	default:
		return 0, false
	}

	switch to {
	case "C":
		return celsius, true
	case "F":
		return convertCelsiusToFahrenheit(celsius), true
	case "K":
		return convertCelsiusToKelvin(celsius), true
	default:
		return 0, false
	}
}

func handleHello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, HTTP!\n"))
}

/*
func main() {
	http.HandleFunc("/tempconv", funct(w http.ResponseWriter, r *http.Request) { // JUST WORK YOU DUMB BITCH
		from := r.URL.Query().get("from")
		to := r.URL.Query().Get("to")
		tempString := r.URL.Query().Get("temp")

		temp, err := strconv.ParseFloat(tempString, 64)
		if err != nil {
			http.Error(w, "temp not valid", http.StatusBadRequest)
			http.StatusRequestURITooLong
		}

		fmt.Fprint(w, "%.2f %s", result, to)
	})

		fmt.Println("Server gestartet auf localhost:1800")
	http.ListenAndServe(":1800", nil)
}
*/

func main() {
	http.HandleFunc("/tempconv", func(w http.ResponseWriter, r *http.Request) {
		from := r.URL.Query().Get("from")
		to := r.URL.Query().Get("to")
		tempString := r.URL.Query().Get("temp")

		temp, err := strconv.ParseFloat(tempString, 64)
		if err != nil {
			http.Error(w, "Ungueltige Temperatur", http.StatusBadRequest)
			return
		}

		result, valid := convertTemperature(temp, from, to)
		if !valid {
			http.Error(w, "Nicht unterstuetzte Einheit", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "%.2f %s", result, to)
	})

	fmt.Println("Server gestartet auf localhost:1800")
	http.ListenAndServe(":1800", nil)
}
