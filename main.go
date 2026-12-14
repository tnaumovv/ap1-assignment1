package main

import (
	"fmt"

	"github.com/tnaumovv/ap1-assignment1/task1/roman"
	"github.com/tnaumovv/ap1-assignment1/task2/inventory"
)

func main() {
	fmt.Println("Task 1: Roman numerals")
	for _, n := range []int{2024, 1994, 2023, 0} {
		value, err := roman.ToRoman(n)
		if err != nil {
			fmt.Printf("ToRoman(%d): error %v\n", n, err)
		} else {
			fmt.Printf("ToRoman(%d) = %s\n", n, value)
		}
	}
	for _, value := range []string{"MMXXIV", "MCMXCIV", "IIII", "IC", "ABC"} {
		n, err := roman.FromRoman(value)
		if err != nil {
			fmt.Printf("FromRoman(%q): error %v\n", value, err)
		} else {
			fmt.Printf("FromRoman(%q) = %d\n", value, n)
		}
	}

	fmt.Println("Task 2: Branch inventory")
	books := inventory.Inventory{}
	_ = inventory.Add(books, "Almaty", "0306406152", 1)
	_ = inventory.Add(books, "Almaty", "123456789X", 2)
	_ = inventory.Add(books, "Astana", "0306406152", 3)
	_ = inventory.Add(books, "Astana", "123456789X", 2)
	_ = inventory.Add(books, "Shymkent", "123456789X", 1)
	_ = inventory.Transfer(books, "Almaty", "Astana", "123456789X", 1)
	fmt.Println(inventory.Report(books))
	fmt.Printf("total 0306406152: %d\n", inventory.Fatal(books, "0306406152"))
}
