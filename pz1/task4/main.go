package main

import "fmt"

// Завдання 4, варіант 6: серед усіх n-значних чисел вказати ті,
// сума цифр яких дорівнює k.
func digitSum(x int) int {
	s := 0
	for x > 0 {
		s += x % 10
		x /= 10
	}
	return s
}

func main() {
	var n, k int

	fmt.Print("Введіть n (кількість цифр, 1-6) та k: ")
	fmt.Scan(&n, &k)

	if n < 1 || n > 6 || k < 1 {
		fmt.Println("Помилка: n має бути від 1 до 6, k - натуральне число")
		return
	}

	// найменше та найбільше n-значні числа
	from := 1
	for i := 1; i < n; i++ {
		from *= 10
	}
	to := from*10 - 1

	count := 0
	for x := from; x <= to; x++ {
		if digitSum(x) == k {
			fmt.Printf("%d ", x)
			count++
			if count%10 == 0 {
				fmt.Println()
			}
		}
	}
	if count%10 != 0 {
		fmt.Println()
	}

	if count == 0 {
		fmt.Println("Таких чисел немає")
	} else {
		fmt.Println("Всього знайдено чисел:", count)
	}
}
