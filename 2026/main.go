package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const puzzleInput = "puzzle_input.txt"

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

func main() {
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

	topInventoryEntries := map[string]*InventoryEntry{
		"first":  {},
		"second": {},
		"third":  {},
	}
	for _, inventoryEntry := range inventory {
		itemCount := inventoryEntry.count
		if itemCount > topInventoryEntries["first"].count {
			topInventoryEntries["third"] = topInventoryEntries["second"]
			topInventoryEntries["second"] = topInventoryEntries["first"]
			topInventoryEntries["first"] = inventoryEntry
			continue
		}
		if itemCount > topInventoryEntries["second"].count {
			topInventoryEntries["third"] = topInventoryEntries["second"]
			topInventoryEntries["second"] = inventoryEntry
			continue
		}
		if itemCount > topInventoryEntries["third"].count {
			topInventoryEntries["third"] = inventoryEntry
		}
	}

	answer := 1
	for k, v := range topInventoryEntries {
		numberId, err := strconv.Atoi(v.id)
		if err != nil {
			fmt.Println("unable to convert item id to int")
		}
		answer *= numberId
		fmt.Printf("%s: %+v\n", k, *v)
	}
	fmt.Printf("First puzzel answer = %d\n", answer)
	// inventory.PrintInventory()
}
