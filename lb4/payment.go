package main

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Перевірка даних банківської картки (навчальна імітація оплати,
// реальне списання коштів не виконується)

// luhn - перевірка контрольної суми номера картки
func luhn(number string) bool {
	sum := 0
	double := false
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

func onlyDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// CheckCard повертає останні 4 цифри картки або помилку
func CheckCard(number, expiry, cvv string, now time.Time) (string, error) {
	number = strings.ReplaceAll(number, " ", "")
	if len(number) != 16 || !onlyDigits(number) {
		return "", errors.New("номер картки має містити 16 цифр")
	}
	if !luhn(number) {
		return "", errors.New("неправильний номер картки (не пройшов перевірку Луна)")
	}
	parts := strings.Split(expiry, "/")
	if len(parts) != 2 {
		return "", errors.New("термін дії вкажіть у форматі ММ/РР")
	}
	month, err1 := strconv.Atoi(parts[0])
	year, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || month < 1 || month > 12 {
		return "", errors.New("неправильний термін дії картки")
	}
	// картка дійсна до кінця вказаного місяця
	end := time.Date(2000+year, time.Month(month)+1, 1, 0, 0, 0, 0, time.Local)
	if !now.Before(end) {
		return "", errors.New("термін дії картки минув")
	}
	if len(cvv) != 3 || !onlyDigits(cvv) {
		return "", errors.New("CVV має складатися з 3 цифр")
	}
	return number[12:], nil
}
