package main

import "fmt"

// Завдання 4, варіант 6. Обробка одновимірного масиву:
// видалення - всі елементи з парними індексами;
// додавання - K елементів у кінець масиву;
// перестановка - поміняти місцями мінімальний і максимальний елементи;
// пошук - перший від'ємний елемент.

func readSlice(n int) []int {
	s := make([]int, n)
	for i := range s {
		fmt.Scan(&s[i])
	}
	return s
}

func main() {
	var n int
	fmt.Print("Кількість елементів: ")
	fmt.Scan(&n)
	if n <= 0 {
		fmt.Println("Кількість має бути більшою за 0")
		return
	}
	fmt.Print("Елементи: ")
	arr := readSlice(n)
	fmt.Println("Початковий масив:", arr)

	// 1. видалення елементів з парними індексами (0, 2, 4, ...)
	var rest []int
	for i, v := range arr {
		if i%2 != 0 {
			rest = append(rest, v)
		}
	}
	arr = rest
	fmt.Println("Після видалення елементів з парними індексами:", arr)

	// 2. додавання K елементів у кінець
	var k int
	fmt.Print("Скільки елементів додати в кінець (K): ")
	fmt.Scan(&k)
	if k > 0 {
		fmt.Print("Нові елементи: ")
		arr = append(arr, readSlice(k)...)
	}
	fmt.Println("Після додавання:", arr)

	if len(arr) == 0 {
		fmt.Println("Масив порожній, подальша обробка неможлива")
		return
	}

	// 3. обмін мінімального і максимального елементів
	iMin, iMax := 0, 0
	for i, v := range arr {
		if v < arr[iMin] {
			iMin = i
		}
		if v > arr[iMax] {
			iMax = i
		}
	}
	arr[iMin], arr[iMax] = arr[iMax], arr[iMin]
	fmt.Printf("Після обміну min (індекс %d) і max (індекс %d): %v\n", iMin, iMax, arr)

	// 4. пошук першого від'ємного
	pos := -1
	for i, v := range arr {
		if v < 0 {
			pos = i
			break
		}
	}
	if pos >= 0 {
		fmt.Printf("Перший від'ємний елемент: %d (індекс %d)\n", arr[pos], pos)
	} else {
		fmt.Println("Від'ємних елементів немає")
	}
}
