package main

import "fmt"

// Завдання 2, варіант 6. Словесний опис шкільних відміток з використанням мапи.
func main() {
	marks := map[int]string{
		1: "погано",
		2: "незадовільно",
		3: "задовільно",
		4: "добре",
		5: "відмінно",
	}

	var m int
	for {
		fmt.Print("Відмітка (0 - вихід): ")
		if _, err := fmt.Scan(&m); err != nil {
			fmt.Println("Потрібно ввести ціле число")
			return
		}
		if m == 0 {
			break
		}
		if text, ok := marks[m]; ok {
			fmt.Printf("%d - %s\n", m, text)
		} else {
			fmt.Println("Відмітки", m, "не існує")
		}
	}
}
