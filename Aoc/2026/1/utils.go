package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func read(path string) ([]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("apertura di %q: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	numbers := []int{}
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		number, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return nil, fmt.Errorf("conversione in intero alla riga %d: %w", lineNumber, err)
		}
		numbers = append(numbers, number)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("lettura di %q: %w", path, err)
	}

	return numbers, nil
}
