package game

import "fmt"

// plural - выбор формы слова по числу.
//
//nolint:mnd // правила русских числительных зависят от последних двух цифр
func plural(n int, one, few, many string) string {
	d := n % 10
	h := n % 100
	switch {
	case d == 1 && h != 11:
		return one
	case (d == 2 || d == 3 || d == 4) && (h < 12 || h > 14):
		return few
	default:
		return many
	}
}

// Marks - "~3 отметки": число отметок на радаре с правильным окончанием.
func Marks(n int) string {
	if n == 0 {
		return "пусто"
	}
	return fmt.Sprintf("~%d %s", n, plural(n, "отметка", "отметки", "отметок"))
}

// Canisters - "1 канистра", "2 канистры", "5 канистр".
func Canisters(n int) string {
	return fmt.Sprintf("%d %s", n, plural(n, "канистра", "канистры", "канистр"))
}
