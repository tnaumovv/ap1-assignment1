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
	valueBySymbol := map[byte]int{'I': 1, 'V': 5, 'X': 10, 'L': 50, 'C': 100, 'D': 500, 'M': 1000}
	for i := 0; i < len(s); i++ {
		if _, ok := valueBySymbol[s[i]]; !ok {
			return 0, fmt.Errorf("invalid symbol '%c'", s[i])
		}
	}
	total := 0
	for i := 0; i < len(s); i++ {
		current := valueBySymbol[s[i]]
		if i+1 < len(s) && current < valueBySymbol[s[i+1]] {
			total -= current
		} else {
			total += current
		}
	}
	canonical, err := ToRoman(total)
	if err != nil || canonical != s {
		return 0, fmt.Errorf("'%s' is not a valid Roman numeral", s)
	}
	return total, nil
}
