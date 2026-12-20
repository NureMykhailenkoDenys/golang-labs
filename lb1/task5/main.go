package main

import "fmt"

// Завдання 5, варіант 6. Знайти номер мінімального непарного числа рядка,
// у якого кількість негативних елементів є парною.
func main() {
	var rows, cols int
	fmt.Print("Розміри матриці (рядки стовпці): ")
	fmt.Scan(&rows, &cols)
	if rows <= 0 || cols <= 0 {
		fmt.Println("Розміри мають бути додатними")
		return
	}

	var a [][]int
	for i := 0; i < rows; i++ {
		row := make([]int, cols)
		fmt.Printf("Рядок %d: ", i+1)
		for j := range row {
			fmt.Scan(&row[j])
		}
		a = append(a, row)
	}

	fmt.Println()
	for i, row := range a {
		negative := 0
		for _, v := range row {
			if v < 0 {
				negative++
			}
		}
		fmt.Printf("Рядок %d %v: від'ємних - %d. ", i+1, row, negative)
		if negative%2 != 0 {
			fmt.Println("Кількість непарна, рядок пропущено")
			continue
		}

		minJ := -1
		for j, v := range row {
			if v%2 != 0 && (minJ == -1 || v < row[minJ]) {
				minJ = j
			}
		}
		if minJ == -1 {
			fmt.Println("Непарних чисел немає")
		} else {
			fmt.Printf("Мінімальне непарне %d, номер %d\n", row[minJ], minJ+1)
		}
	}
}
