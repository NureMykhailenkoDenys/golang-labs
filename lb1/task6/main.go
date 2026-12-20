package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
)

// Завдання 6, варіант 6. Якщо слово парної довжини, вставити в його середину «-».

// insertDash повертає слово з дефісом посередині, якщо довжина парна
func insertDash(word []rune) string {
	if len(word)%2 != 0 {
		return string(word)
	}
	half := len(word) / 2
	return string(word[:half]) + "-" + string(word[half:])
}

func main() {
	fmt.Println("Введіть рядок:")
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	text = strings.TrimRight(text, "\r\n")

	// слово - послідовність літер, решта символів (пробіли, розділові знаки)
	// переноситься в результат без змін
	var result strings.Builder
	var word []rune
	for _, r := range text {
		if unicode.IsLetter(r) || r == '\'' || r == '’' {
			word = append(word, r)
			continue
		}
		if len(word) > 0 {
			result.WriteString(insertDash(word))
			word = word[:0]
		}
		result.WriteRune(r)
	}
	if len(word) > 0 {
		result.WriteString(insertDash(word))
	}

	fmt.Println("Результат:")
	fmt.Println(result.String())
}
