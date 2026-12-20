// Пакет school - робота з текстовим файлом структур "Школяр" (завдання 2, варіант 6).
// Кожен запис зберігається одним рядком, поля розділені символом ';'.
package school

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Pupil struct {
	FullName   string
	Class      string
	Phone      string
	Math       int // оцінки за 12-бальною шкалою
	Physics    int
	Ukrainian  int
	Literature int
}

func (p Pupil) Marks() []int {
	return []int{p.Math, p.Physics, p.Ukrainian, p.Literature}
}

func (p Pupil) line() string {
	return fmt.Sprintf("%s;%s;%s;%d;%d;%d;%d", p.FullName, p.Class, p.Phone,
		p.Math, p.Physics, p.Ukrainian, p.Literature)
}

func parse(line string) (Pupil, error) {
	f := strings.Split(line, ";")
	if len(f) != 7 {
		return Pupil{}, errors.New("неправильна кількість полів")
	}
	p := Pupil{FullName: f[0], Class: f[1], Phone: f[2]}
	marks := []*int{&p.Math, &p.Physics, &p.Ukrainian, &p.Literature}
	for i, m := range marks {
		v, err := strconv.Atoi(f[3+i])
		if err != nil || v < 1 || v > 12 {
			return Pupil{}, fmt.Errorf("неправильна оцінка '%s'", f[3+i])
		}
		*m = v
	}
	return p, nil
}

// Write створює (перезаписує) файл і записує в нього список учнів
func Write(path string, list []Pupil) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, p := range list {
		if _, err := fmt.Fprintln(f, p.line()); err != nil {
			return err
		}
	}
	return nil
}

// Read читає всі записи з файлу
func Read(path string) ([]Pupil, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var list []Pupil
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		p, err := parse(sc.Text())
		if err != nil {
			return nil, fmt.Errorf("рядок %d: %v", n, err)
		}
		list = append(list, p)
	}
	return list, sc.Err()
}

// Print виводить вміст файлу у вигляді таблиці
func Print(path string) error {
	list, err := Read(path)
	if err != nil {
		return err
	}
	fmt.Printf("%-3s %-26s %-5s %-14s %4s %4s %4s %4s\n", "№", "ПІБ", "Клас", "Телефон", "Мат", "Фіз", "Укр", "Літ")
	for i, p := range list {
		fmt.Printf("%-3d %-26s %-5s %-14s %4d %4d %4d %4d\n", i+1, p.FullName, p.Class, p.Phone,
			p.Math, p.Physics, p.Ukrainian, p.Literature)
	}
	if len(list) == 0 {
		fmt.Println("(файл порожній)")
	}
	return nil
}

// RemoveLowMarks видаляє з файлу учнів, які мають менше 5 балів хоча б з одного предмета.
// Повертає кількість видалених записів.
func RemoveLowMarks(path string) (int, error) {
	list, err := Read(path)
	if err != nil {
		return 0, err
	}
	var rest []Pupil
	for _, p := range list {
		low := false
		for _, m := range p.Marks() {
			if m < 5 {
				low = true
				break
			}
		}
		if !low {
			rest = append(rest, p)
		}
	}
	return len(list) - len(rest), Write(path, rest)
}

// AppendK додає K записів у кінець файлу
func AppendK(path string, add []Pupil) error {
	for _, p := range add {
		for _, m := range p.Marks() {
			if m < 1 || m > 12 {
				panic(fmt.Sprintf("оцінка %d поза межами 1-12 у записі %s", m, p.FullName))
			}
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, p := range add {
		if _, err := fmt.Fprintln(f, p.line()); err != nil {
			return err
		}
	}
	return nil
}
