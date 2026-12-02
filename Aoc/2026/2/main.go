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

    res1 := 0
	currentpos := 0

	for _, destination := range program { 

		steps, targetPosInPattern := calcDistance(pattern, currentpos, destination) 

		res1 += steps
		currentpos = targetPosInPattern
	}

	fmt.Println(res1)
	return nil
}


func calcDistance(pattern []rune, start int, target rune) (int,int) {
    targetPosInPattern := slices.Index(pattern, target)
   
    steps := (targetPosInPattern - start + limit) % limit

    if steps == 0 {
        steps = limit
    }

    return steps, targetPosInPattern
}


