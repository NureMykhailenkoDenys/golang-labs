package main

import (
	"bufio"
	"fmt"
	"os"

	"lb2/textutil"
)

// Завдання 4, варіант 6. Видалити з рядка всі слова, що починаються на голосну літеру.

// Filter - інтерфейс обробника тексту
type Filter interface {
	Apply(t textutil.Text) (textutil.Text, []string)
}

type VowelFilter struct{}

func (VowelFilter) Apply(t textutil.Text) (textutil.Text, []string) {
	return t.RemoveVowelWords()
}

func main() {
	in := bufio.NewScanner(os.Stdin)
	var f Filter = VowelFilter{}
	for {
		fmt.Println("Введіть рядок (порожній рядок - вихід):")
		if !in.Scan() || in.Text() == "" {
			break
		}
		res, removed := f.Apply(textutil.Text(in.Text()))
		fmt.Println("Видалені слова:", removed)
		fmt.Println("Результат:", res)
		fmt.Println()
	}
}
