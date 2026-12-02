package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

const puzzleInput = "puzzle_input.txt"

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
	var numbers []int
	for scanner.Scan() {
		line := scanner.Text()
		n, err := strconv.Atoi(line)
		check(err)
		numbers = append(numbers, n)
	}
	check(scanner.Err())
	fmt.Println(numbers)
}
