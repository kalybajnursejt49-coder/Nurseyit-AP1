package inventory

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
	if inv == nil {
		return fmt.Errorf("inventory is nil")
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
	books, ok := inv[branch]
	if !ok {
		return fmt.Errorf("unknown branch %q", branch)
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
	if from == to {
		return fmt.Errorf("cannot transfer within branch %s", from)
	}
	if err := Remove(inv, from, isbn, n); err != nil {
		return fmt.Errorf("transfer: %w", err)
	}
	return Add(inv, to, isbn, n)
}

func Total(inv Inventory, isbn string) int {
	total := 0
	for _, books := range inv {
		total += books[isbn]
	}
	return total
}

func Report(inv Inventory) string {
	var lines []string
	for branch, books := range inv {
		var parts []string
		for isbn, count := range books {
			parts = append(parts, fmt.Sprintf("%s=%d", isbn, count))
		}
		sort.Strings(parts)
		lines = append(lines, branch+": "+strings.Join(parts, ", "))
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}
