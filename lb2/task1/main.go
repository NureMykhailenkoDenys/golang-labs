package main

import (
	"errors"
	"fmt"
)

// Завдання 1, варіант 6. Дано дійсні числа a1, ..., a2n.
// Знайти max(a1 + a2n, a2 + a2n-1, ..., an + an+1).

func readArray() ([]float64, error) {
	var n int
	fmt.Print("Введіть n (масив міститиме 2n чисел): ")
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		return nil, errors.New("n має бути натуральним числом")
	}
	a := make([]float64, 2*n)
	fmt.Printf("Елементи масиву (%d шт.): ", 2*n)
	for i := range a {
		if _, err := fmt.Scan(&a[i]); err != nil {
			return nil, fmt.Errorf("елемент %d введено неправильно", i+1)
		}
	}
	return a, nil
}

func printArray(a []float64) {
	for i, v := range a {
		fmt.Printf("a%d=%g ", i+1, v)
	}
	fmt.Println()
}

// maxPairSum повертає максимальну суму пари симетричних елементів
// і номери елементів цієї пари
func maxPairSum(a []float64) (max float64, i1, i2 int) {
	n := len(a) / 2
	max = a[0] + a[len(a)-1]
	i1, i2 = 1, len(a)
	for i := 1; i < n; i++ {
		s := a[i] + a[len(a)-1-i]
		if s > max {
			max, i1, i2 = s, i+1, len(a)-i
		}
	}
	return
}

func main() {
	a, err := readArray()
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	fmt.Print("Масив: ")
	printArray(a)

	n := len(a) / 2
	fmt.Println("Суми пар:")
	for i := 0; i < n; i++ {
		fmt.Printf("  a%d + a%d = %g\n", i+1, len(a)-i, a[i]+a[len(a)-1-i])
	}
	max, i1, i2 := maxPairSum(a)
	fmt.Printf("Максимум: %g (a%d + a%d)\n", max, i1, i2)
}
