package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"push-swap/internal/parser"
	"push-swap/internal/stack"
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

	s := stack.New(numbers)
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !s.Do(line) {
			fmt.Fprintln(os.Stderr, "Error")
			os.Exit(1)
		}
	}

	if s.Sorted() {
		fmt.Println("OK")
	} else {
		fmt.Println("KO")
	}
}
