package main

import "fmt"

// Завдання 1, варіант 6: трикутник зі сторонами a, b, c є рівностороннім.
// Програма лінійна, без операторів розгалуження.
func main() {
	var a, b, c float64

	fmt.Print("Введіть сторони трикутника a b c: ")
	fmt.Scan(&a, &b, &c)

	// трикутник існує, якщо сторони додатні і виконується нерівність трикутника
	exists := a > 0 && b > 0 && c > 0 && a+b > c && a+c > b && b+c > a
	equilateral := exists && a == b && b == c

	fmt.Println("Трикутник існує:", exists)
	fmt.Println("Трикутник рівносторонній:", equilateral)
}
