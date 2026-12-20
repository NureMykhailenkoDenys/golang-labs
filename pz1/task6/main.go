package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Завдання 6, варіант 6: масив STUD1 з 10 структур STUDENT,
// впорядкування за алфавітом, вивести студентів, у яких усі оцінки 2.

const count = 10

type STUDENT struct {
	NAME  string
	GROUP string
	SES   [5]int
}

// порядок літер українського алфавіту; звичайне порівняння рядків
// ставить І, Ї, Є, Ґ після Я, тому порівнюємо за номером літери
const alphabet = "абвгґдеєжзиіїйклмнопрстуфхцчшщьюя"

func letterPos(r rune) int {
	r = []rune(strings.ToLower(string(r)))[0]
	i := strings.IndexRune(alphabet, r)
	if i < 0 {
		return 1000 + int(r) // інші символи - в кінець
	}
	return len([]rune(alphabet[:i]))
}

func lessUA(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	for i := 0; i < len(ra) && i < len(rb); i++ {
		pa, pb := letterPos(ra[i]), letterPos(rb[i])
		if pa != pb {
			return pa < pb
		}
	}
	return len(ra) < len(rb)
}

func main() {
	var STUD1 [count]STUDENT
	in := bufio.NewScanner(os.Stdin)

	fmt.Println("Введіть дані про", count, "студентів.")
	fmt.Println("Спочатку прізвище та ініціали, далі рядок: група і 5 оцінок.")

	for i := 0; i < count; i++ {
		fmt.Printf("Студент %d, прізвище та ініціали: ", i+1)
		if !in.Scan() {
			fmt.Println("Помилка читання")
			return
		}
		STUD1[i].NAME = strings.TrimSpace(in.Text())

		fmt.Print("Група та оцінки: ")
		if !in.Scan() {
			fmt.Println("Помилка читання")
			return
		}
		parts := strings.Fields(in.Text())
		if len(parts) != 6 {
			fmt.Println("Помилка: потрібно ввести групу і рівно 5 оцінок")
			return
		}
		STUD1[i].GROUP = parts[0]
		for j := 0; j < 5; j++ {
			m, err := strconv.Atoi(parts[j+1])
			if err != nil || m < 1 || m > 5 {
				fmt.Println("Помилка: оцінка має бути цілим числом від 1 до 5")
				return
			}
			STUD1[i].SES[j] = m
		}
	}

	// сортування бульбашкою за прізвищем (за алфавітом)
	for i := 0; i < count-1; i++ {
		for j := 0; j < count-1-i; j++ {
			if lessUA(STUD1[j+1].NAME, STUD1[j].NAME) {
				STUD1[j], STUD1[j+1] = STUD1[j+1], STUD1[j]
			}
		}
	}

	fmt.Println("\nСписок студентів за алфавітом:")
	for i, s := range STUD1 {
		fmt.Printf("%2d. %-16s %-10s %v\n", i+1, s.NAME, s.GROUP, s.SES)
	}

	fmt.Println("\nСтуденти, у яких усі оцінки 2:")
	found := false
	for _, s := range STUD1 {
		allTwo := true
		for _, m := range s.SES {
			if m != 2 {
				allTwo = false
				break
			}
		}
		if allTwo {
			fmt.Printf("%s, група %s\n", s.NAME, s.GROUP)
			found = true
		}
	}
	if !found {
		fmt.Println("Таких студентів немає")
	}
}
