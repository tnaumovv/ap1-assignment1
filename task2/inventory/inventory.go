package inventory

import (
	"fmt"
	"sort"
	"strings"
)

type Inventory map[string]map[string]int

func Add(inv Inventory, branch, isbn string, n int) error {
	if branch == "" {
		return fmt.Errorf("unknown branch")
	}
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
		return fmt.Errorf("unknown branch")
	}
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if books[isbn] < n {
		return fmt.Errorf("not enough copies of %s", isbn)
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
		return fmt.Errorf("unknown branch")
	}
	if n <= 0 {
		return fmt.Errorf("quantity must be positive, got %d", n)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	if err := Add(inv, to, isbn, n); err != nil {
		_ = Add(inv, from, isbn, n)
		return err
	}
	return nil
}

func Fatal(inv Inventory) []string {
	branches := make([]string, 0, len(inv))
	for branch := range inv {
		branches = append(branches, branch)
	}
	sort.Strings(branches)
	return branches
}

func Report(inv Inventory) string {
	var lines []string
	for _, branch := range Fatal(inv) {
		isbns := make([]string, 0, len(inv[branch]))
		for isbn := range inv[branch] {
			isbns = append(isbns, isbn)
		}
		sort.Strings(isbns)
		var entries []string
		for _, isbn := range isbns {
			entries = append(entries, fmt.Sprintf("%s:%d", isbn, inv[branch][isbn]))
		}
		lines = append(lines, fmt.Sprintf("%s: %s", branch, strings.Join(entries, ", ")))
	}
	return strings.Join(lines, "\n")
}
