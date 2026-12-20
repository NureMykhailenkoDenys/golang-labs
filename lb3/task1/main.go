package main

import (
	"fmt"
	"math/rand"
	"os"

	"lb3/numfile"
)

// Завдання 1, варіант 06. Сформувати файл із модулів цілих чисел.
// Знайти середнє геометричне значень компонент з непарними номерами.
func main() {
	const path = "abs_numbers.txt"

	var n int
	fmt.Print("Кількість чисел: ")
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		fmt.Println("Помилка: потрібне натуральне число")
		return
	}
	var mode string
	fmt.Print("Ввести числа вручну (r) чи згенерувати випадково (g)? ")
	fmt.Scan(&mode)

	nums := make([]int, n)
	if mode == "r" {
		fmt.Print("Числа: ")
		for i := range nums {
			if _, err := fmt.Scan(&nums[i]); err != nil {
				fmt.Println("Помилка введення:", err)
				return
			}
		}
	} else {
		for i := range nums {
			nums[i] = rand.Intn(41) - 20 // від -20 до 20
		}
	}
	fmt.Println("Початкові числа:", nums)

	if err := numfile.WriteAbs(path, nums); err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	data, err := numfile.ReadInts(path)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	fmt.Println("Компоненти файлу", path+":", data)

	odd := []int{}
	for i := 0; i < len(data); i += 2 {
		odd = append(odd, data[i])
	}
	fmt.Println("Компоненти з непарними номерами:", odd)

	g, err := numfile.SafeGeoMeanOdd(data)
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	fmt.Printf("Середнє геометричне: %.4f\n", g)

	// демонстрація обробки помилок
	fmt.Println("\nПеревірка помилок:")
	if _, err := numfile.ReadInts("missing.txt"); err != nil {
		fmt.Println(" 1)", err)
	}
	os.WriteFile("bad.txt", []byte("5\nабв\n7\n"), 0644)
	if _, err := numfile.ReadInts("bad.txt"); err != nil {
		fmt.Println(" 2)", err)
	}
	if _, err := numfile.SafeGeoMeanOdd([]int{4, 1, -9}); err != nil {
		fmt.Println(" 3)", err)
	}
	os.Remove("bad.txt")
}
