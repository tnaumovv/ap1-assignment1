package main

import (
	"errors"
	"fmt"
)

func ToRoman(n int) (string, error) {
	if n < 1 || n > 3999 {
		return "", fmt.Errorf("%d is out of range 1..3999", n)
	}

	nums := []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}

	res := ""
	for i := 0; i < len(nums); i++ {
		for n >= nums[i] {
			res += syms[i]
			n -= nums[i]
		}
	}
	return res, nil
}

func symVal(ch rune) int {
	switch ch {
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

func FromRoman(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty string")
	}

	runes := []rune(s)
	for _, r := range runes {
		if symVal(r) == 0 {
			return 0, fmt.Errorf("invalid symbol '%c' in %q", r, s)
		}
	}

	total := 0
	for i := 0; i < len(runes); i++ {
		cur := symVal(runes[i])
		if i+1 < len(runes) && cur < symVal(runes[i+1]) {
			total -= cur
		} else {
			total += cur
		}
	}

	check, err := ToRoman(total)
	if err != nil || check != s {
		return 0, fmt.Errorf("%q is not a valid Roman numeral", s)
	}

	return total, nil
}

func main() {
	for _, n := range []int{1994, 2026, 3999, 0, 4000} {
		r, err := ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d): error: %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, r)
		}
	}

	for _, s := range []string{"MCMXCIV", "IIII", "IC", "ABC"} {
		v, err := FromRoman(s)
		if err != nil {
			fmt.Printf("FromRoman(%q): error: %v\n", s, err)
		} else {
			fmt.Printf("FromRoman(%q) = %d\n", s, v)
		}
	}

	ok := true
	for n := 1; n <= 3999; n++ {
		r, err := ToRoman(n)
		if err != nil {
			ok = false
			break
		}
		v, err := FromRoman(r)
		if err != nil || v != n {
			ok = false
			break
		}
	}
	if ok {
		fmt.Println("round trip 1..3999: OK")
	}
}
