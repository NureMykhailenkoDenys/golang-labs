package main

import "fmt"

// Завдання 2, варіант 6: визначити, на якій осі лежить точка A(x, y).
func main() {
	var x, y float64

	fmt.Print("Введіть координати точки A (x y): ")
	_, err := fmt.Scan(&x, &y)
	if err != nil {
		fmt.Println("Помилка: координати мають бути числами")
		return
	}

	if x == 0 && y == 0 {
		fmt.Println("Точка A збігається з початком координат (лежить на обох осях)")
	} else if x == 0 {
		fmt.Println("Точка A лежить на осі OY")
	} else if y == 0 {
		fmt.Println("Точка A лежить на осі OX")
	} else {
		fmt.Println("Точка A не лежить на жодній осі")
	}
}
