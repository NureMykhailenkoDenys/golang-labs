package main

import (
	"fmt"
	"math"
)

// Завдання 3, варіант 6. Табулювання функції
//
//	     x / (15x^2),  якщо x^2 + y^2 <= a^2
//	f = {
//	     x^2 + e^x,    якщо x^2 + y^2 > a^2
//
// x на [-3; 3], крок 0.5, a = 5.3, y = 1.1
func main() {
	const (
		a    = 5.3
		y    = 1.1
		xMin = -3.0
		xMax = 3.0
		h    = 0.5
	)

	fmt.Println("+-------+----------------------+")
	fmt.Println("|   x   |         f(x)         |")
	fmt.Println("+-------+----------------------+")

	steps := int(math.Round((xMax - xMin) / h))
	for i := 0; i <= steps; i++ {
		x := xMin + float64(i)*h
		var line string
		if x*x+y*y <= a*a {
			if x == 0 {
				line = "не визначено (x=0)"
			} else {
				line = fmt.Sprintf("%.6f", x/(15*x*x))
			}
		} else {
			line = fmt.Sprintf("%.6f", x*x+math.Exp(x))
		}
		fmt.Printf("| %5.1f | %20s |\n", x, line)
	}
	fmt.Println("+-------+----------------------+")
}
