package roman

import (
	"fmt"
	"strings"
)

var values = []struct {
	value  int
	symbol string
}{
	{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
	{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
	{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
}

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range 1-3999", n)
	}
	var result strings.Builder
	for _, item := range values {
		for n >= item.value {
			result.WriteString(item.symbol)
			n -= item.value
		}
	}
	return result.String(), nil
}

func FromRoman(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty string is not a valid Roman numeral")
	}
	valueBySymbol := func(symbol byte) int {
		switch symbol {
		case 'I':
			return 1
		case 'V':
			return 5
		case 'X':
			return 10
		case 'L':
			return 50
		case 'C':
			return 100
		case 'D':
			return 500
		case 'M':
			return 1000
		default:
			return 0
		}
	}
	for i := 0; i < len(s); i++ {
		if valueBySymbol(s[i]) == 0 {
			return 0, fmt.Errorf("invalid symbol '%c' in '%s'", s[i], s)
		}
	}
	total := 0
	for i := 0; i < len(s); i++ {
		current := valueBySymbol(s[i])
		if i+1 < len(s) && current < valueBySymbol(s[i+1]) {
			total -= current
		} else {
			total += current
		}
	}
	canonical, err := ToRoman(total)
	if err != nil || canonical != s {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}
	return total, nil
}
