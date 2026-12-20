package main

import "fmt"

// Завдання 3, варіант 6: словесний опис шкільних відміток.
func main() {
	var mark int

	fmt.Print("Введіть відмітку (1-5): ")
	fmt.Scan(&mark)

	switch mark {
	case 1:
		fmt.Println("1 - погано")
	case 2:
		fmt.Println("2 - незадовільно")
	case 3:
		fmt.Println("3 - задовільно")
	case 4:
		fmt.Println("4 - добре")
	case 5:
		fmt.Println("5 - відмінно")
	default:
		fmt.Println("Такої відмітки немає, потрібно число від 1 до 5")
	}
}
