package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type occurrence struct {
	n     int
	times int
}

func main() {
	if len(os.Args) != 2 {
		os.Exit(1)
	}

	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("apertura di %q: %w", path, err)
	}
	
	defer file.Close()

	scanner := bufio.NewScanner(file)
	counter := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		number, _ := strconv.Atoi(line)
		counter[number]++
	}

	occurrencies := []occurrence{}
	for n, times := range counter {
		occurrencies = append(occurrencies, occurrence{n: n, times: times})
	}

	sort.Slice(occurrencies, func(i, j int) bool {
		return occurrencies[i].times > occurrencies[j].times
	})

	top3 := occurrencies[:3]
	last3 := occurrencies[len(occurrencies)-3:]

	result1 := top3[0].n * top3[1].n * top3[2].n
	result2 := last3[0].n * last3[1].n * last3[2].n

	fmt.Println(result1)
	fmt.Println(result2)


	return nil
}
