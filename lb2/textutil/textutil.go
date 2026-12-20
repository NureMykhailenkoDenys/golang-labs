// Пакет textutil містить власні функції для обробки рядків (завдання 4-5).
package textutil

import "errors"

const vowels = "аеєиіїоуюяАЕЄИІЇОУЮЯaeiouyAEIOUY"

// IsVowel перевіряє, чи є символ голосною літерою (українська або латиниця)
func IsVowel(r rune) bool {
	for _, v := range vowels {
		if r == v {
			return true
		}
	}
	return false
}

// IsSpace - пробільні символи
func IsSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// Words ділить рядок на слова за пробілами
func Words(s string) []string {
	var words []string
	var cur []rune
	for _, r := range s {
		if IsSpace(r) {
			if len(cur) > 0 {
				words = append(words, string(cur))
				cur = nil
			}
		} else {
			cur = append(cur, r)
		}
	}
	if len(cur) > 0 {
		words = append(words, string(cur))
	}
	return words
}

// Join з'єднує слова через роздільник
func Join(words []string, sep string) string {
	res := ""
	for i, w := range words {
		if i > 0 {
			res += sep
		}
		res += w
	}
	return res
}

// firstLetter повертає першу літеру слова, пропускаючи лапки, дужки тощо
func firstLetter(w string) (rune, bool) {
	for _, r := range w {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= 'А' && r <= 'я') ||
			r == 'і' || r == 'ї' || r == 'є' || r == 'ґ' || r == 'І' || r == 'Ї' || r == 'Є' || r == 'Ґ' {
			return r, true
		}
	}
	return 0, false
}

// Text - тип рядка з методами обробки
type Text string

// RemoveVowelWords видаляє слова, що починаються на голосну літеру
func (t Text) RemoveVowelWords() (Text, []string) {
	var kept, removed []string
	for _, w := range Words(string(t)) {
		if r, ok := firstLetter(w); ok && IsVowel(r) {
			removed = append(removed, w)
		} else {
			kept = append(kept, w)
		}
	}
	return Text(Join(kept, " ")), removed
}

// ---------- переведення рядка в ціле число ----------

var ErrEmpty = errors.New("порожній рядок")

// digitValue повертає значення цифри в системі числення до 16
func digitValue(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	}
	return -1
}

// ToDecimal переводить запис числа в системі base у десяткове ціле
func ToDecimal(s string, base int) (int64, error) {
	if s == "" {
		return 0, ErrEmpty
	}
	const limit = int64(1) << 62
	var res int64
	for _, r := range s {
		d := digitValue(r)
		if d < 0 || d >= base {
			return 0, errors.New("недопустимий символ '" + string(r) + "'")
		}
		res = res*int64(base) + int64(d)
		if res > limit {
			return 0, errors.New("число занадто велике")
		}
	}
	return res, nil
}

// HasPrefix - власна перевірка префікса без пакета strings
func HasPrefix(s, p string) bool {
	return len(s) >= len(p) && s[:len(p)] == p
}
