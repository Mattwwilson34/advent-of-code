package days

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

const puzzleInput = "days/day01/puzzle_input.txt"

type InventoryEntry struct {
	id    string
	count int
}

type Inventory map[string]*InventoryEntry

func (inv Inventory) TotalUniqueItems() int {
	return len(inv)
}

func (inv Inventory) PrintInventory() {
	for k, v := range inv {
		fmt.Printf("%s: %+v\n", k, *v)
	}
}

func (inv Inventory) TotalItems() int {
	total := 0
	for _, entry := range inv {
		total += entry.count
	}
	return total
}

func check(e error) {
	if e != nil {
		fmt.Println(e)
		os.Exit(1)
	}
}

func Day01Solve() {
	cwd, err := os.Getwd()
	check(err)
	puzzleInputPath := filepath.Join(cwd, puzzleInput)
	if puzzleInputPath == "" {
		fmt.Println("expected puzzle input path got empty string")
		os.Exit(1)
	}

	f, err := os.Open(puzzleInputPath)
	check(err)
	scanner := bufio.NewScanner(f)
	inventory := Inventory{}
	linesScanned := 0
	for scanner.Scan() {
		linesScanned += 1
		itemId := scanner.Text()
		if _, ok := inventory[itemId]; ok {
			inventory[itemId].count++
			continue
		}
		inventory[itemId] = &InventoryEntry{
			id:    itemId,
			count: 1,
		}
	}
	check(scanner.Err())
	fmt.Printf("lines scanned: %d\n", linesScanned)
	fmt.Printf("total inventory items: %d\n", inventory.TotalItems())
	fmt.Printf("unique inventory items: %d\n", inventory.TotalUniqueItems())

	sortedInventory := []InventoryEntry{}
	for _, entry := range inventory {
		sortedInventory = append(sortedInventory, *entry)
	}
	slices.SortFunc(sortedInventory, func(a, b InventoryEntry) int {
		return cmp.Compare(a.count, b.count)
	})
	for _, entry := range sortedInventory[:3] {
		fmt.Println(entry)
	}
	for _, entry := range sortedInventory[len(sortedInventory)-3:] {
		fmt.Println(entry)
	}

}
