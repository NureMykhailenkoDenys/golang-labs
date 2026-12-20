package main

import "fmt"

// Завдання 7, варіант 6.
// Структура person {name, age}; пошук: вік більше 25 років;
// обробка масиву рядків: видалити рядок з початку масиву.

type person struct {
	name string
	age  int
}

func main() {
	people := []person{
		{"Олександр", 19},
		{"Катерина", 27},
		{"Богдан", 25},
		{"Світлана", 34},
		{"Тарас", 22},
		{"Валентина", 41},
	}

	fmt.Println("Усі люди:")
	for i, p := range people {
		fmt.Printf("%d. %-10s %d\n", i+1, p.name, p.age)
	}

	fmt.Println("\nВік більше 25 років:")
	var older []person
	for _, p := range people {
		if p.age > 25 {
			older = append(older, p)
		}
	}
	if len(older) == 0 {
		fmt.Println("немає")
	}
	for _, p := range older {
		fmt.Printf("  %s (%d)\n", p.name, p.age)
	}

	// масив рядків - імена знайдених людей
	var lines []string
	for _, p := range older {
		lines = append(lines, fmt.Sprintf("%s, %d р.", p.name, p.age))
	}
	fmt.Printf("\nМасив рядків: %q\n", lines)

	var k int
	fmt.Print("Скільки рядків видалити з початку масиву: ")
	fmt.Scan(&k)
	if k < 0 || k > len(lines) {
		fmt.Println("Неможливо видалити", k, "рядків, у масиві їх", len(lines))
		return
	}
	lines = lines[k:]
	fmt.Printf("Масив після видалення: %q\n", lines)
}
