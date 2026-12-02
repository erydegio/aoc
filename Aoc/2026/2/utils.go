package main

import (
	"fmt"
	"os"
)

func readLine(path string) ([]rune, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading %q: %w", path, err)
	}
	  fmt.Println(string(file))
	return []rune(string(file)), nil
}

