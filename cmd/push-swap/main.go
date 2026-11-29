package main

import (
	"fmt"
	"os"

	"push-swap/internal/parser"
	"push-swap/internal/solver"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		return
	}

	numbers, err := parser.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error")
		os.Exit(1)
	}

	for _, move := range solver.Solve(numbers) {
		fmt.Println(move)
	}
}
