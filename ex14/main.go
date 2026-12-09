package main

import "fmt"

func computeGrade(gotPoints float64, maxPoints float64) float64 {
	grade := 0.00
	grade = (gotPoints/maxPoints)*5 + 1
	return grade
}

func main() {
	x := computeGrade(40, 100)
	y := computeGrade(24, 24)
	z := computeGrade(48, 93)

	fmt.Print(x, y, z) // 3.00, 6.00, 3.58
}
