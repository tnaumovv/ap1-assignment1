package main

import (
	"fmt"

	"github.com/tnaumovv/ap1-assignment1/task1/roman"
)

func main() {
	for _, n := range []int{2024, 1994, 2023, 0, 4000} {
		value, err := roman.ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d) error: %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, value)
		}
	}

	for _, numeral := range []string{"MMXXIV", "MCMXCIV", "IIII", "IC", "ABC"} {
		value, err := roman.FromRoman(numeral)
		if err != nil {
			fmt.Printf("FromRoman(%q) error: %v\n", numeral, err)
		} else {
			fmt.Printf("FromRoman(%q) = %d\n", numeral, value)
		}
	}

	for n := 1; n <= 3999; n++ {
		numeral, err := roman.ToRoman(n)
		if err != nil {
			fmt.Printf("round trip %d: FAIL (%v)\n", n, err)
			return
		}
		value, err := roman.FromRoman(numeral)
		if err != nil || value != n {
			fmt.Printf("round trip %d: FAIL\n", n)
			return
		}
	}
	fmt.Println("round trip 1..3999: OK")
}
