package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"lb2/textutil"
)

// Завдання 5, варіант 6. Функція обчислення значення цілого числа за рядком,
// що є записом числа в десятковій, 16-річній або двійковій системі.
// Запис: 255, 0xFF (або FFh), 0b1010 (або 1010b); можливий знак мінус.

// Converter - інтерфейс для різних систем числення
type Converter interface {
	Match(s string) (digits string, ok bool)
	Base() int
	Name() string
}

type Hex struct{}
type Bin struct{}
type Dec struct{}

func (Hex) Base() int    { return 16 }
func (Hex) Name() string { return "шістнадцяткова" }
func (Hex) Match(s string) (string, bool) {
	if textutil.HasPrefix(s, "0x") || textutil.HasPrefix(s, "0X") {
		return s[2:], true
	}
	if len(s) > 1 && (s[len(s)-1] == 'h' || s[len(s)-1] == 'H') {
		return s[:len(s)-1], true
	}
	return "", false
}

func (Bin) Base() int    { return 2 }
func (Bin) Name() string { return "двійкова" }
func (Bin) Match(s string) (string, bool) {
	if textutil.HasPrefix(s, "0b") || textutil.HasPrefix(s, "0B") {
		return s[2:], true
	}
	if len(s) > 1 && (s[len(s)-1] == 'b' || s[len(s)-1] == 'B') {
		return s[:len(s)-1], true
	}
	return "", false
}

func (Dec) Base() int                     { return 10 }
func (Dec) Name() string                  { return "десяткова" }
func (Dec) Match(s string) (string, bool) { return s, true }

// порядок важливий: десяткова перевіряється останньою
var converters = []Converter{Hex{}, Bin{}, Dec{}}

// ParseNumber - основна функція завдання
func ParseNumber(s string) (int64, string, error) {
	s = textutil.Join(textutil.Words(s), "")
	if s == "" {
		return 0, "", textutil.ErrEmpty
	}
	sign := int64(1)
	if s[0] == '-' || s[0] == '+' {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	for _, c := range converters {
		if digits, ok := c.Match(s); ok {
			v, err := textutil.ToDecimal(digits, c.Base())
			if err != nil {
				return 0, c.Name(), err
			}
			return sign * v, c.Name(), nil
		}
	}
	return 0, "", errors.New("невідомий формат")
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Запис числа (порожній рядок - вихід): ")
		if !in.Scan() || in.Text() == "" {
			break
		}
		v, system, err := ParseNumber(in.Text())
		if err != nil {
			fmt.Printf("  Помилка (%s): %v\n", system, err)
			continue
		}
		fmt.Printf("  Система: %s, значення: %d\n", system, v)
	}
}
