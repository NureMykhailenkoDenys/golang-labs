package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lb3/school"
)

// Завдання 2, варіант 6. Структура "Школяр".
// Видалити всі елементи, які мають менше 5 балів хоча б з одного предмета.
// Додати K елементів у кінець файлу.

const path = "pupils.txt"

var in = bufio.NewScanner(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	in.Scan()
	return strings.TrimSpace(in.Text())
}

// readPupil зчитує дані одного учня з клавіатури
func readPupil() (school.Pupil, error) {
	p := school.Pupil{
		FullName: ask("  ПІБ: "),
		Class:    ask("  Клас: "),
		Phone:    ask("  Телефон: "),
	}
	f := strings.Fields(ask("  Оцінки (мат фіз укр літ): "))
	if len(f) != 4 {
		return p, fmt.Errorf("потрібно 4 оцінки")
	}
	marks := []*int{&p.Math, &p.Physics, &p.Ukrainian, &p.Literature}
	for i := range marks {
		v, err := strconv.Atoi(f[i])
		if err != nil {
			return p, fmt.Errorf("оцінка '%s' не є числом", f[i])
		}
		*marks[i] = v
	}
	return p, nil
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Аварійне завершення, паніку перехоплено:", r)
		}
	}()

	start := []school.Pupil{
		{"Бондаренко Ігор Петрович", "9-А", "+380501234567", 10, 9, 11, 12},
		{"Гнатюк Оксана Василівна", "9-А", "+380672223344", 4, 7, 9, 10},
		{"Дяченко Максим Ігорович", "10-Б", "+380935556677", 8, 8, 6, 7},
		{"Захарченко Олена Юріївна", "10-Б", "+380661112233", 12, 11, 3, 9},
		{"Ковальова Дарина Сергіївна", "11-А", "+380507778899", 7, 5, 5, 6},
		{"Литвиненко Артем Олегович", "11-А", "+380989990000", 6, 2, 4, 8},
	}

	// 1. створення файлу
	if err := school.Write(path, start); err != nil {
		fmt.Println("Помилка запису:", err)
		return
	}
	// 2. виведення
	fmt.Println("1-2. Створений файл", path+":")
	school.Print(path)

	// 3. видалення
	removed, err := school.RemoveLowMarks(path)
	if err != nil {
		fmt.Println("Помилка видалення:", err)
		return
	}
	fmt.Printf("\n3. Видалено учнів з оцінкою менше 5: %d\n", removed)

	// 4. додавання K записів у кінець
	k, err := strconv.Atoi(ask("\n4. Скільки учнів додати (K): "))
	if err != nil || k < 0 {
		fmt.Println("K має бути невід'ємним цілим числом")
		return
	}
	var add []school.Pupil
	for i := 0; i < k; i++ {
		fmt.Printf("Учень %d:\n", i+1)
		p, err := readPupil()
		if err != nil {
			fmt.Println("Помилка:", err)
			return
		}
		add = append(add, p)
	}
	if err := school.AppendK(path, add); err != nil {
		fmt.Println("Помилка додавання:", err)
		return
	}

	// 5. виведення зміненого файлу
	fmt.Println("\n5. Змінений файл:")
	school.Print(path)
}
