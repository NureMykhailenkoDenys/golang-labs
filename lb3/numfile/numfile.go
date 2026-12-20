// Пакет numfile - функції для роботи з файлами числових даних (завдання 1, варіант 06).
package numfile

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

var ErrEmpty = errors.New("файл не містить даних")

// WriteAbs формує файл із модулів цілих чисел (по одному числу в рядку)
func WriteAbs(path string, nums []int) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("не вдалося створити файл: %w", err)
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for _, n := range nums {
		if n < 0 {
			n = -n
		}
		fmt.Fprintln(w, n)
	}
	return w.Flush()
}

// ReadInts читає всі компоненти файлу
func ReadInts(path string) ([]int, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("файл %s не існує", path)
	}
	if err != nil {
		return nil, fmt.Errorf("не вдалося відкрити файл: %w", err)
	}
	defer f.Close()

	var res []int
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		s := strings.TrimSpace(sc.Text())
		if s == "" {
			continue
		}
		v, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("рядок %d: '%s' не є цілим числом", line, s)
		}
		res = append(res, v)
	}
	if len(res) == 0 {
		return nil, ErrEmpty
	}
	return res, sc.Err()
}

// GeoMeanOdd - середнє геометричне компонент з непарними номерами (1, 3, 5, ...).
// Обчислюється через логарифми, щоб уникнути переповнення добутку.
func GeoMeanOdd(nums []int) (float64, error) {
	if len(nums) == 0 {
		return 0, ErrEmpty
	}
	sumLog := 0.0
	k := 0
	for i := 0; i < len(nums); i += 2 {
		if nums[i] < 0 {
			panic(fmt.Sprintf("від'ємна компонента %d у файлі модулів", nums[i]))
		}
		if nums[i] == 0 {
			return 0, nil // якщо є нуль, добуток і середнє дорівнюють нулю
		}
		sumLog += math.Log(float64(nums[i]))
		k++
	}
	return math.Exp(sumLog / float64(k)), nil
}

// SafeGeoMeanOdd перехоплює паніку і повертає її як помилку
func SafeGeoMeanOdd(nums []int) (res float64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("відновлено після паніки: %v", r)
		}
	}()
	return GeoMeanOdd(nums)
}
