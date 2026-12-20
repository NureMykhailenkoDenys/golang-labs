package main

import "fmt"

// Завдання 5, варіант 6: знайти добуток додатних чисел другого рядка матриці.
func main() {
	var rows, cols int

	fmt.Print("Кількість рядків і стовпців матриці: ")
	fmt.Scan(&rows, &cols)
	if rows < 2 || cols < 1 {
		fmt.Println("Помилка: у матриці має бути щонайменше 2 рядки")
		return
	}

	// матриця як зріз зрізів
	matrix := make([][]float64, rows)
	for i := 0; i < rows; i++ {
		matrix[i] = make([]float64, cols)
		fmt.Printf("Рядок %d: ", i+1)
		for j := 0; j < cols; j++ {
			fmt.Scan(&matrix[i][j])
		}
	}

	fmt.Println("Матриця:")
	for _, row := range matrix {
		for _, v := range row {
			fmt.Printf("%7.2f", v)
		}
		fmt.Println()
	}

	product := 1.0
	positive := 0
	for _, v := range matrix[1] {
		if v > 0 {
			product *= v
			positive++
		}
	}

	if positive == 0 {
		fmt.Println("У другому рядку немає додатних чисел")
	} else {
		fmt.Printf("Додатних чисел у другому рядку: %d\n", positive)
		fmt.Printf("Їх добуток: %g\n", product)
	}
}
