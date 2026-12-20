package main

import (
	"fmt"
	"math"
)

// Завдання 1, варіант 6. Дано три точки A(x1, y1), B(x2, y2), C(x3, y3).
// Визначити, чи лежать вони на одній прямій. Якщо ні - обчислити кут ABC.
func main() {
	var x1, y1, x2, y2, x3, y3 float64

	fmt.Print("Координати точки A (x y): ")
	fmt.Scan(&x1, &y1)
	fmt.Print("Координати точки B (x y): ")
	fmt.Scan(&x2, &y2)
	fmt.Print("Координати точки C (x y): ")
	fmt.Scan(&x3, &y3)

	// вектори BA і BC
	bax, bay := x1-x2, y1-y2
	bcx, bcy := x3-x2, y3-y2

	// векторний добуток дорівнює нулю, якщо точки на одній прямій
	cross := bax*bcy - bay*bcx
	const eps = 1e-9
	oneLine := math.Abs(cross) < eps

	if oneLine {
		fmt.Println("Точки A, B, C лежать на одній прямій")
		return
	}

	dot := bax*bcx + bay*bcy
	lenBA := math.Hypot(bax, bay)
	lenBC := math.Hypot(bcx, bcy)
	angle := math.Acos(dot/(lenBA*lenBC)) * 180 / math.Pi

	fmt.Println("Точки не лежать на одній прямій")
	fmt.Printf("Кут ABC = %.2f°\n", angle)
}
