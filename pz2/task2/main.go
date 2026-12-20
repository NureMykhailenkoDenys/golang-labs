package main

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// Варіант 6.
// 1) функція з параметрами, що замовчуються: друк прізвища, адреси та віку;
// 2) функція зі змінним числом параметрів: максимальний елемент
//    серед параметрів, що стоять на непарних місцях;
// 3) перевизначені методи: сортування масиву методом простого вибору;
// 4) метод половинного ділення для 0.25x^3 + x - 1.2502 = 0 на [0; 2].

// базова структура
type Person struct {
	Surname   string
	Name      string
	Address   string
	BirthDate time.Time
}

// структура варіанту наслідує Person (вбудовування)
type Employee struct {
	Person
	Position string
	Salary   float64
}

func date(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
}

// вік на задану дату
func (p Person) AgeOn(day time.Time) int {
	age := day.Year() - p.BirthDate.Year()
	b := p.BirthDate
	if day.Month() < b.Month() || (day.Month() == b.Month() && day.Day() < b.Day()) {
		age--
	}
	return age
}

// ---------- 1. Друк прізвища, адреси та віку ----------

// параметри задані явно
func printExplicit(surname, address string, age int) {
	fmt.Printf("%-12s | %-30s | %d р.\n", surname, address, age)
}

// параметри задані неявно: дата, на яку рахується вік, і роздільник
// можна не передавати, тоді беруться значення за замовчуванням
type PrintOptions struct {
	OnDate time.Time
	Sep    string
}

func printPerson(p Person, opts ...PrintOptions) {
	o := PrintOptions{OnDate: time.Now(), Sep: " | "}
	if len(opts) > 0 {
		if !opts[0].OnDate.IsZero() {
			o.OnDate = opts[0].OnDate
		}
		if opts[0].Sep != "" {
			o.Sep = opts[0].Sep
		}
	}
	fmt.Println(strings.Join([]string{p.Surname, p.Address,
		fmt.Sprintf("%d р.", p.AgeOn(o.OnDate))}, o.Sep))
}

// частина параметрів явно (people), частина неявно (необов'язкова дата)
func printList(people []Employee, onDate ...time.Time) {
	day := time.Now()
	if len(onDate) > 0 {
		day = onDate[0]
	}
	for _, e := range people {
		printExplicit(e.Surname, e.Address, e.AgeOn(day))
	}
}

// ---------- 2. Максимум серед параметрів на непарних місцях ----------

func maxOddPlaces(nums ...float64) (float64, error) {
	if len(nums) == 0 {
		return 0, errors.New("не передано жодного параметра")
	}
	max := nums[0]
	for i := 2; i < len(nums); i += 2 { // місця 1, 3, 5, ... мають індекси 0, 2, 4, ...
		if nums[i] > max {
			max = nums[i]
		}
	}
	return max, nil
}

// ---------- 3. Сортування простим вибором (однойменні методи) ----------

type IntArray []int
type EmployeeList []Employee

func (a IntArray) SelectionSort() {
	for i := 0; i < len(a)-1; i++ {
		min := i
		for j := i + 1; j < len(a); j++ {
			if a[j] < a[min] {
				min = j
			}
		}
		a[i], a[min] = a[min], a[i]
	}
}

// для списку працівників сортуємо за датою народження (від старшого до молодшого)
func (list EmployeeList) SelectionSort() {
	for i := 0; i < len(list)-1; i++ {
		min := i
		for j := i + 1; j < len(list); j++ {
			if list[j].BirthDate.Before(list[min].BirthDate) {
				min = j
			}
		}
		list[i], list[min] = list[min], list[i]
	}
}

// ---------- 4. Метод половинного ділення ----------

type Equation interface {
	F(x float64) float64
}

type Cubic struct {
	A, B, C float64 // A*x^3 + B*x + C
}

func (c *Cubic) F(x float64) float64 {
	return c.A*x*x*x + c.B*x + c.C
}

func bisection(eq Equation, a, b, eps float64) (root float64, iter int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("паніка: %v", r)
		}
	}()
	if eq == nil {
		panic("рівняння не задано")
	}
	if eq.F(a)*eq.F(b) > 0 {
		return 0, 0, errors.New("на відрізку немає зміни знаку функції")
	}
	for b-a > eps {
		iter++
		c := (a + b) / 2
		if eq.F(a)*eq.F(c) <= 0 {
			b = c
		} else {
			a = c
		}
	}
	return (a + b) / 2, iter, nil
}

func main() {
	staff := []Employee{
		{Person{"Ткаченко", "Олег", "м. Харків, вул. Сумська, 12", date(1990, 4, 15)}, "інженер", 28000},
		{Person{"Савчук", "Ірина", "м. Полтава, вул. Шевченка, 5", date(1985, 11, 2)}, "бухгалтер", 25000},
		{Person{"Мороз", "Андрій", "м. Харків, просп. Науки, 40", date(2001, 7, 30)}, "програміст", 35000},
		{Person{"Гончар", "Наталія", "м. Ізюм, вул. Миру, 8", date(1978, 1, 20)}, "менеджер", 30000},
	}
	fixed := date(2026, 12, 1)

	fmt.Println("1. Друк прізвища, адреси та віку")
	fmt.Println("Явні параметри:")
	printExplicit(staff[0].Surname, staff[0].Address, staff[0].AgeOn(fixed))
	fmt.Println("Без необов'язкових параметрів (вік на сьогодні):")
	printPerson(staff[1].Person)
	fmt.Println("З необов'язковими параметрами:")
	printPerson(staff[2].Person, PrintOptions{OnDate: fixed, Sep: " ; "})
	fmt.Println("Частина параметрів явно, частина ні:")
	printList(staff, fixed)

	fmt.Println("\n2. Максимум серед параметрів на непарних місцях")
	m, _ := maxOddPlaces(3, 100, 7.5, -2, 6, 50, 1)
	fmt.Println("maxOddPlaces(3, 100, 7.5, -2, 6, 50, 1) =", m)
	nums := []float64{-4, 9, -1, 12}
	m, _ = maxOddPlaces(nums...)
	fmt.Println("maxOddPlaces(-4, 9, -1, 12) =", m)
	if _, err := maxOddPlaces(); err != nil {
		fmt.Println("maxOddPlaces() -> помилка:", err)
	}

	fmt.Println("\n3. Сортування методом простого вибору")
	arr := IntArray{42, -7, 15, 0, 8, 23, -1}
	fmt.Println("Масив до сортування:   ", arr)
	arr.SelectionSort()
	fmt.Println("Масив після сортування:", arr)
	list := EmployeeList(staff)
	list.SelectionSort()
	fmt.Println("Працівники за датою народження:")
	for _, e := range list {
		fmt.Printf("  %-9s %s  %s\n", e.Surname, e.BirthDate.Format("02.01.2006"), e.Position)
	}

	fmt.Println("\n4. Метод половинного ділення: 0.25x^3 + x - 1.2502 = 0, [0; 2]")
	eq := &Cubic{A: 0.25, B: 1, C: -1.2502}
	root, n, err := bisection(eq, 0, 2, 1e-4)
	if err != nil {
		fmt.Println("Помилка:", err)
	} else {
		fmt.Printf("Корінь x = %.4f, ітерацій: %d, f(x) = %.2e\n", root, n, eq.F(root))
		fmt.Printf("Відхилення від точного значення 1,0001: %.5f\n", math.Abs(root-1.0001))
	}
	_, _, err = bisection(eq, 2, 3, 1e-4)
	fmt.Println("Відрізок [2; 3]:", err)
	_, _, err = bisection(nil, 0, 2, 1e-4)
	fmt.Println("Рівняння nil:", err)
}
