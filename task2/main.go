package main

import (
	"fmt"
	"sort"
	"strings"
)

type Inventory map[string]map[string]int

func Add(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if inv[branch] == nil {
		inv[branch] = make(map[string]int)
	}
	inv[branch][isbn] += n
	return nil
}

func Remove(inv Inventory, branch, isbn string, n int) error {
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	b, exists := inv[branch]
	if !exists || b == nil {
		return fmt.Errorf("unknown branch %q", branch)
	}
	if b[isbn] < n {
		return fmt.Errorf("branch %s has only %d copies of %s", branch, b[isbn], isbn)
	}
	b[isbn] -= n
	if b[isbn] == 0 {
		delete(b, isbn)
	}
	if len(b) == 0 {
		delete(inv, branch)
	}
	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if from == to {
		return fmt.Errorf("transfer: within branch %s", from)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	return Add(inv, to, isbn, n)
}

func Total(inv Inventory, isbn string) int {
	sum := 0
	for _, b := range inv {
		sum += b[isbn]
	}
	return sum
}

func Report(inv Inventory) string {
	var branches []string
	for b := range inv {
		branches = append(branches, b)
	}
	sort.Strings(branches)

	var out []string
	for _, b := range branches {
		var isbns []string
		for code := range inv[b] {
			isbns = append(isbns, code)
		}
		sort.Strings(isbns)

		var items []string
		for _, code := range isbns {
			items = append(items, fmt.Sprintf("%s=%d", code, inv[b][code]))
		}
		out = append(out, fmt.Sprintf("%s: %s", b, strings.Join(items, ", ")))
	}
	return strings.Join(out, "\n")
}

func main() {
	inv := make(Inventory)

	Add(inv, "Astana", "0306406152", 4)
	Add(inv, "Astana", "123456789X", 2)
	Add(inv, "Almaty", "0306406152", 1)
	Add(inv, "Shymkent", "123456789X", 1)

	fmt.Println(Report(inv))
	fmt.Printf("total 0306406152: %d\n", Total(inv, "0306406152"))

	if err := Transfer(inv, "Astana", "Almaty", "0306406152", 2); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Remove(inv, "Almaty", "0306406152", 3); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Remove(inv, "Shymkent", "123456789X", 1); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Remove(inv, "Aktobe", "123456789X", 1); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Add(inv, "Almaty", "123456789X", -2); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Transfer(inv, "Astana", "Almaty", "123456789X", 5); err != nil {
		fmt.Printf("error: %v\n", err)
	}
	if err := Transfer(inv, "Astana", "Astana", "123456789X", 1); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	fmt.Println("-- After changes --")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total 0306406152: %d\n", len(inv), Total(inv, "0306406152"))
}
