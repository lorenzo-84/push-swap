package parser

import (
	"errors"
	"strconv"
	"strings"
)

// Parse transforme les arguments en liste d'entiers.
// Une erreur est renvoyée si un argument n'est pas un entier ou s'il y a un doublon.
func Parse(args []string) ([]int, error) {
	var numbers []int
	seen := map[int]bool{}

	for _, field := range strings.Fields(strings.Join(args, " ")) {
		n, err := strconv.ParseInt(field, 10, 32)
		if err != nil {
			return nil, errors.New("not an integer: " + field)
		}
		if seen[int(n)] {
			return nil, errors.New("duplicate: " + field)
		}
		seen[int(n)] = true
		numbers = append(numbers, int(n))
	}
	return numbers, nil
}
