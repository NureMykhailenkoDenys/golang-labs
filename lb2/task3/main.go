package main

import (
	"fmt"
	"math"
)

// Завдання 3, варіант 6. Дано послідовність b1, ..., bn. Отримати квадратну
// матрицю порядку n з чисел b1, ..., bn, b1^2, ..., bn^2, ..., b1^n, ..., bn^n,
// розташованих за діагональною схемою.

// Scheme визначає порядок обходу клітинок матриці
type Scheme interface {
	Name() string
	Order(n int) [][2]int
}

// DiagonalScheme - заповнення побічними діагоналями від лівого верхнього
// кута до правого нижнього, кожна діагональ зверху вниз
type DiagonalScheme struct{}

func (DiagonalScheme) Name() string { return "діагональна схема (варіант 6)" }

func (DiagonalScheme) Order(n int) [][2]int {
	var cells [][2]int
	for s := 0; s <= 2*(n-1); s++ {
		for i := 0; i < n; i++ {
			j := s - i
			if j >= 0 && j < n {
				cells = append(cells, [2]int{i, j})
			}
		}
	}
	return cells
}

// RowScheme - звичайне заповнення по рядках (для порівняння)
type RowScheme struct{}

func (RowScheme) Name() string { return "заповнення по рядках" }

func (RowScheme) Order(n int) [][2]int {
	var cells [][2]int
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			cells = append(cells, [2]int{i, j})
		}
	}
	return cells
}

// values формує послідовність b1..bn, b1^2..bn^2, ..., b1^n..bn^n
func values(b []float64) []float64 {
	n := len(b)
	var v []float64
	for p := 1; p <= n; p++ {
		for _, x := range b {
			v = append(v, math.Pow(x, float64(p)))
		}
	}
	return v
}

func build(s Scheme, b []float64) [][]float64 {
	n := len(b)
	m := make([][]float64, n)
	for i := range m {
		m[i] = make([]float64, n)
	}
	v := values(b)
	for k, cell := range s.Order(n) {
		m[cell[0]][cell[1]] = v[k]
	}
	return m
}

func show(m [][]float64) {
	for _, row := range m {
		for _, x := range row {
			fmt.Printf("%8g", x)
		}
		fmt.Println()
	}
}

func main() {
	var n int
	fmt.Print("n = ")
	if _, err := fmt.Scan(&n); err != nil || n <= 0 || n > 8 {
		fmt.Println("n має бути від 1 до 8")
		return
	}
	b := make([]float64, n)
	fmt.Print("b1..bn: ")
	for i := range b {
		fmt.Scan(&b[i])
	}
	fmt.Println("Послідовність значень:", values(b))

	for _, s := range []Scheme{DiagonalScheme{}, RowScheme{}} {
		fmt.Println("\nМатриця,", s.Name()+":")
		show(build(s, b))
	}
}
