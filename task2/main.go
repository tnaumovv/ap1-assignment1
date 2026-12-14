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
	books, ok := inv[branch]
	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
	}
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if books[isbn] < n {
		return fmt.Errorf("branch %s has only %d copies of %s", branch, books[isbn], isbn)
	}
	books[isbn] -= n
	if books[isbn] == 0 {
		delete(books, isbn)
	}
	if len(books) == 0 {
		delete(inv, branch)
	}
	return nil
}

func Transfer(inv Inventory, from, to, isbn string, n int) error {
	if _, ok := inv[from]; !ok {
		return fmt.Errorf("unknown branch %q", from)
	}
	if _, ok := inv[to]; !ok {
		return fmt.Errorf("unknown branch %q", to)
	}
	if from == to {
		return fmt.Errorf("cannot transfer within branch %s", from)
	}
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	return Add(inv, to, isbn, n)
}

func Fatal(inv Inventory, isbn string) int {
	total := 0
	for _, books := range inv {
		total += books[isbn]
	}
	return total
}

func Report(inv Inventory) string {
	branches := make([]string, 0, len(inv))
	for branch := range inv {
		branches = append(branches, branch)
	}
	sort.Strings(branches)

	var lines []string
	for _, branch := range branches {
		isbns := make([]string, 0, len(inv[branch]))
		for isbn := range inv[branch] {
			isbns = append(isbns, isbn)
		}
		sort.Strings(isbns)

		var entries []string
		for _, isbn := range isbns {
			entries = append(entries, fmt.Sprintf("%s:%d", isbn, inv[branch][isbn]))
		}
		lines = append(lines, fmt.Sprintf("%s %s", branch, strings.Join(entries, ", ")))
	}
	return strings.Join(lines, "\n")
}

func showError(err error) {
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}
}

func main() {
	const isbn1 = "0306406152"
	const isbn2 = "123456789X"

	inv := Inventory{}
	showError(Add(inv, "Almaty", isbn1, 6))
	showError(Add(inv, "Almaty", isbn2, 2))
	showError(Add(inv, "Astana", isbn2, 1))
	showError(Add(inv, "Astana", isbn1, 1))
	showError(Add(inv, "Shymkent", isbn2, 1))
	fmt.Println(Report(inv))
	fmt.Printf("total %s: %d\n", isbn1, Fatal(inv, isbn1))

	showError(Remove(inv, "Almaty", isbn1, 3))
	showError(Remove(inv, "Shymkent", isbn2, 1))
	showError(Transfer(inv, "Astana", "Almaty", isbn2, 1))
	showError(Transfer(inv, "Almaty", "Astana", isbn2, 1))
	showError(Transfer(inv, "Almaty", "Aktobe", isbn1, 1))
	showError(Add(inv, "Almaty", isbn1, -1))
	showError(Add(inv, "Astana", isbn2, 2))
	showError(Transfer(inv, "Astana", "Almaty", isbn2, 6))
	showError(Transfer(inv, "Astana", "Astana", isbn2, 1))

	fmt.Println("--- after changes ---")
	fmt.Println(Report(inv))
	fmt.Printf("branches: %d | total %s: %d\n", len(inv), isbn1, Fatal(inv, isbn1))
}
