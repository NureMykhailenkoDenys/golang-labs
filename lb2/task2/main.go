package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Завдання 2, варіант 6. Дано послідовності a0..a30, b0..b30, c0..c30.
// Обчислити для заданого x:
//   (a0*x^30 + ... + a29*x + a30) / (b0*(x-1)^30 + ... + b30)
//   - (c0*(2x+1)^30 + ... + c29*(2x+1) + c30)

const degree = 30

// Poly - коефіцієнти многочлена від старшого степеня до вільного члена
type Poly [degree + 1]float64

// Load заповнює многочлен з рядка чисел (метод з покажчиком на приймач)
func (p *Poly) Load(line string) error {
	fields := strings.Fields(line)
	if len(fields) != degree+1 {
		return fmt.Errorf("потрібно %d коефіцієнт, отримано %d", degree+1, len(fields))
	}
	for i, f := range fields {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil {
			return fmt.Errorf("коефіцієнт %d: %v", i, err)
		}
		p[i] = v
	}
	return nil
}

// Value обчислює значення многочлена в точці t за схемою Горнера
func (p *Poly) Value(t float64) float64 {
	res := 0.0
	for _, c := range p {
		res = res*t + c
	}
	return res
}

// readCoefficients читає три многочлени з файлу; параметри передаються через покажчики
func readCoefficients(path string, a, b, c *Poly) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	polys := []*Poly{a, b, c}
	names := "abc"
	i := 0
	for sc.Scan() && i < 3 {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := polys[i].Load(line); err != nil {
			return fmt.Errorf("послідовність %c: %v", names[i], err)
		}
		i++
	}
	if i < 3 {
		return errors.New("у файлі менше трьох послідовностей")
	}
	return nil
}

// expression обчислює весь вираз
func expression(a, b, c *Poly, x float64) (float64, error) {
	den := b.Value(x - 1)
	if den == 0 {
		return 0, errors.New("знаменник дорівнює нулю")
	}
	return a.Value(x)/den - c.Value(2*x+1), nil
}

func main() {
	var a, b, c Poly
	if err := readCoefficients("coeffs.txt", &a, &b, &c); err != nil {
		fmt.Println("Помилка читання коефіцієнтів:", err)
		return
	}
	fmt.Println("a:", a)
	fmt.Println("b:", b)
	fmt.Println("c:", c)

	var x float64
	for {
		fmt.Print("x (або q для виходу): ")
		if _, err := fmt.Scan(&x); err != nil {
			break
		}
		fmt.Printf("  A(x) = %.6g, B(x-1) = %.6g, C(2x+1) = %.6g\n", a.Value(x), b.Value(x-1), c.Value(2*x+1))
		res, err := expression(&a, &b, &c, x)
		if err != nil {
			fmt.Println("  Помилка:", err)
			continue
		}
		fmt.Printf("  Значення виразу: %.6g\n", res)
	}
}
