package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"sync"
)

// Завдання 3, варіант 6. Рівняння tg(x) - (x+1)/2 = 0 на [0; pi/4], похибка 1e-5.
// Відрізки локалізації коренів шукаються методом сканування, корені уточнюються
// методами дихотомії та парабол (Мюллера) паралельно в горутинах.

const eps = 1e-5

func f(x float64) float64 {
	return math.Tan(x) - (x+1)/2
}

type Segment struct{ A, B float64 }

type Result struct {
	Method string
	Seg    Segment
	Root   float64
	Iter   int
	Err    error
}

// scan ділить відрізок на parts частин, кожну частину переглядає окрема горутина
// з кроком h і надсилає знайдені відрізки зі зміною знаку в канал
func scan(a, b, h float64, parts int) []Segment {
	out := make(chan Segment)
	var wg sync.WaitGroup
	width := (b - a) / float64(parts)
	for p := 0; p < parts; p++ {
		wg.Add(1)
		go func(lo, hi float64) {
			defer wg.Done()
			for x := lo; x < hi-1e-12; x += h {
				x2 := math.Min(x+h, hi)
				if f(x) == 0 || f(x)*f(x2) < 0 {
					out <- Segment{x, x2}
				}
			}
		}(a+float64(p)*width, a+float64(p+1)*width)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	var segs []Segment
	for s := range out {
		segs = append(segs, s)
	}
	return segs
}

func bisection(s Segment) (float64, int, error) {
	a, b := s.A, s.B
	if f(a)*f(b) > 0 {
		return 0, 0, errors.New("на кінцях відрізка однаковий знак")
	}
	iter := 0
	for b-a > 2*eps {
		iter++
		c := (a + b) / 2
		if f(a)*f(c) <= 0 {
			b = c
		} else {
			a = c
		}
	}
	return (a + b) / 2, iter, nil
}

// parabola - метод парабол (Мюллера): через три точки проводиться парабола,
// наступне наближення - її корінь, найближчий до останньої точки
func parabola(s Segment) (float64, int, error) {
	x0, x1, x2 := s.A, s.B, (s.A+s.B)/2
	for iter := 1; iter <= 100; iter++ {
		f0, f1, f2 := f(x0), f(x1), f(x2)
		h1, h2 := x1-x0, x2-x1
		d1, d2 := (f1-f0)/h1, (f2-f1)/h2
		a := (d2 - d1) / (h2 + h1)
		b := a*h2 + d2
		disc := b*b - 4*a*f2
		if disc < 0 {
			disc = 0
		}
		den := b + math.Sqrt(disc)
		if math.Abs(b-math.Sqrt(disc)) > math.Abs(den) {
			den = b - math.Sqrt(disc)
		}
		if den == 0 {
			panic("знаменник у методі парабол дорівнює нулю")
		}
		dx := -2 * f2 / den
		x3 := x2 + dx
		if math.IsNaN(x3) || math.IsInf(x3, 0) {
			panic("метод парабол розійшовся")
		}
		if math.Abs(dx) < eps {
			return x3, iter, nil
		}
		x0, x1, x2 = x1, x2, x3
	}
	return x2, 100, errors.New("перевищено кількість ітерацій")
}

// solve запускає метод у горутині; паніка перехоплюється і передається як помилка
func solve(name string, method func(Segment) (float64, int, error), s Segment, res chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	r := Result{Method: name, Seg: s}
	defer func() {
		if p := recover(); p != nil {
			r.Err = fmt.Errorf("паніка: %v", p)
		}
		res <- r
	}()
	r.Root, r.Iter, r.Err = method(s)
}

func main() {
	a, b := 0.0, math.Pi/4
	h := 0.05

	fmt.Printf("Рівняння: tg(x) - (x+1)/2 = 0, відрізок [0; %.6f], eps = %g\n", b, eps)
	segs := scan(a, b, h, 4)
	fmt.Printf("Сканування з кроком %.2f (4 горутини), знайдено відрізків: %d\n", h, len(segs))
	for _, s := range segs {
		fmt.Printf("  [%.4f; %.4f]  f(a)=%.5f  f(b)=%.5f\n", s.A, s.B, f(s.A), f(s.B))
	}
	if len(segs) == 0 {
		fmt.Println("Коренів на відрізку не знайдено")
		return
	}

	results := make(chan Result, 2*len(segs)+1)
	var wg sync.WaitGroup
	for _, s := range segs {
		wg.Add(2)
		go solve("дихотомії", bisection, s, results, &wg)
		go solve("парабол", parabola, s, results, &wg)
	}
	// окремий запуск на відрізку без кореня - для перевірки обробки помилки
	wg.Add(1)
	go solve("дихотомії", bisection, Segment{0, 0.3}, results, &wg)

	wg.Wait()
	close(results)

	file, err := os.Create("results.txt")
	if err != nil {
		fmt.Println("Не вдалося створити файл:", err)
		return
	}
	defer file.Close()

	header := fmt.Sprintf("%-10s %-18s %-12s %-10s %-12s\n", "Метод", "Відрізок", "Корінь", "Ітерацій", "|f(x)|")
	fmt.Print("\n" + header)
	fmt.Fprint(file, header)
	for r := range results {
		var line string
		seg := fmt.Sprintf("[%.4f; %.4f]", r.Seg.A, r.Seg.B)
		if r.Err != nil {
			line = fmt.Sprintf("%-10s %-18s помилка: %v\n", r.Method, seg, r.Err)
		} else {
			line = fmt.Sprintf("%-10s %-18s %-12.7f %-10d %-12.2e\n", r.Method, seg, r.Root, r.Iter, math.Abs(f(r.Root)))
		}
		fmt.Print(line)
		fmt.Fprint(file, line)
	}
	fmt.Println("\nРезультати записано у файл results.txt")
}
