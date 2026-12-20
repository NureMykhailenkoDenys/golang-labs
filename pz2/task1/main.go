package main

import (
	"errors"
	"fmt"
)

// Варіант 6.
// Одновимірний масив: видалити з масиву всі числа Фібоначчі.
// Двовимірний масив: відсортувати за спаданням стовпці матриці.

type Vector []int
type Matrix [][]int

// ---------- введення ----------

func readVector() (Vector, error) {
	var n int
	fmt.Print("Кількість елементів масиву: ")
	if _, err := fmt.Scan(&n); err != nil || n <= 0 {
		return nil, errors.New("кількість елементів має бути додатним цілим числом")
	}
	v := make(Vector, n)
	fmt.Print("Елементи масиву: ")
	for i := range v {
		if _, err := fmt.Scan(&v[i]); err != nil {
			return nil, fmt.Errorf("елемент %d не є цілим числом", i+1)
		}
	}
	return v, nil
}

func readMatrix() (Matrix, error) {
	var rows, cols int
	fmt.Print("Кількість рядків і стовпців матриці: ")
	if _, err := fmt.Scan(&rows, &cols); err != nil || rows <= 0 || cols <= 0 {
		return nil, errors.New("розміри матриці мають бути додатними цілими числами")
	}
	m := make(Matrix, rows)
	for i := range m {
		m[i] = make([]int, cols)
		fmt.Printf("Рядок %d: ", i+1)
		for j := range m[i] {
			if _, err := fmt.Scan(&m[i][j]); err != nil {
				return nil, fmt.Errorf("елемент [%d][%d] не є цілим числом", i+1, j+1)
			}
		}
	}
	return m, nil
}

// ---------- а) методи з однаковими іменами для різних типів ----------

func isFibonacci(x int) bool {
	if x < 0 {
		return false
	}
	a, b := 0, 1
	for a < x {
		a, b = b, a+b
	}
	return a == x
}

// Process для масиву: видаляє числа Фібоначчі
func (v *Vector) Process() {
	result := Vector{}
	for _, x := range *v {
		if !isFibonacci(x) {
			result = append(result, x)
		}
	}
	*v = result
}

// Process для матриці: сортує кожен стовпець за спаданням (сортування вставками)
func (m Matrix) Process() {
	cols := len(m[0])
	for _, row := range m {
		if len(row) != cols {
			panic("рядки матриці мають різну довжину")
		}
	}
	for j := 0; j < cols; j++ {
		for i := 1; i < len(m); i++ {
			key := m[i][j]
			k := i - 1
			for k >= 0 && m[k][j] < key {
				m[k+1][j] = m[k][j]
				k--
			}
			m[k+1][j] = key
		}
	}
}

func (v Vector) Print() {
	if len(v) == 0 {
		fmt.Println("[] (масив порожній)")
		return
	}
	fmt.Println(v)
}

func (m Matrix) Print() {
	for _, row := range m {
		for _, x := range row {
			fmt.Printf("%5d", x)
		}
		fmt.Println()
	}
}

// ---------- б) інтерфейс замість окремих викликів ----------

type Processor interface {
	Process()
	Print()
}

// safeProcess викликає обробку через інтерфейс і перехоплює паніку
func safeProcess(name string, p Processor) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Помилка під час обробки:", r)
		}
	}()
	fmt.Println(name, "до обробки:")
	p.Print()
	p.Process()
	fmt.Println(name, "після обробки:")
	p.Print()
}

func main() {
	v, err := readVector()
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}
	m, err := readMatrix()
	if err != nil {
		fmt.Println("Помилка:", err)
		return
	}

	// копії, щоб показати обидва способи на однакових даних
	v2 := append(Vector{}, v...)
	m2 := make(Matrix, len(m))
	for i := range m {
		m2[i] = append([]int{}, m[i]...)
	}

	fmt.Println("\n--- а) Виклик методів Process ---")
	v.Process()
	fmt.Print("Масив без чисел Фібоначчі: ")
	v.Print()
	m.Process()
	fmt.Println("Матриця зі стовпцями за спаданням:")
	m.Print()

	fmt.Println("\n--- б) Виклик через інтерфейс Processor ---")
	items := []Processor{&v2, m2}
	names := []string{"Масив", "Матриця"}
	for i, p := range items {
		safeProcess(names[i], p)
	}

	fmt.Println("\n--- Перевірка обробки паніки ---")
	bad := Matrix{{1, 2, 3}, {4, 5}}
	safeProcess("Неправильна матриця", bad)
}
