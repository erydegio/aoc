package main

import (
	"fmt"
	"os"
	"slices"
)

var pattern = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
var limit = len(pattern)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Uso: go run . <percorso-file>")
		os.Exit(1)
	}

	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path string) error {
	
	program, _ := readLine(path)

    firstCost := totalCost(program)
	reArrange(program)
	newCost := totalCost(program)

	fmt.Println(firstCost, newCost)
	return nil
}

func totalCost(program []rune) int {
    res := 0
	currentpos := 0

	for _, destination := range program { 
		steps, targetPos := distance(pattern, currentpos, destination) 
		res += steps
		currentpos = targetPos
	}

	return res
}

func reArrange(program []rune) {

	currentpos := 0

    slices.SortFunc(program, func(a, b rune) int {
        distancea, _ := distance(pattern, currentpos, a)
        distanceb, _ := distance(pattern, currentpos, b)
        return distanceb - distancea
    })
}


func distance(pattern []rune, start int, target rune) (int,int) {
    targetPos := slices.Index(pattern, target)
   
    steps := (targetPos - start + limit) % limit

    if steps == 0 {
        steps = limit
    }

    return steps, targetPos
}


