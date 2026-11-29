package solver

import (
	"fmt"

	"push-swap/internal/stack"
)

var allMoves = []string{"pa", "pb", "sa", "sb", "ss", "ra", "rb", "rr", "rra", "rrb", "rrr"}

// Solve renvoie les instructions qui trient les nombres.
func Solve(numbers []int) []string {
	// on remplace chaque nombre par son rang (0 = le plus petit)
	ranks := make([]int, len(numbers))
	for i := range numbers {
		for j := range numbers {
			if numbers[j] < numbers[i] {
				ranks[i]++
			}
		}
	}

	s := stack.New(ranks)
	if s.Sorted() {
		return nil
	}
	if len(ranks) <= 6 {
		return shortest(s)
	}
	return byChunks(s)
}

// shortest essaie toutes les instructions, niveau par niveau.
// Le premier état trié trouvé est donc atteint avec le moins d'instructions.
func shortest(start *stack.Stacks) []string {
	previous := map[string]string{} // état -> état d'avant
	used := map[string]string{}     // état -> instruction utilisée pour y arriver

	startKey := fmt.Sprint(start.A, start.B)
	previous[startKey] = ""
	queue := []*stack.Stacks{start}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		currentKey := fmt.Sprint(current.A, current.B)

		for _, move := range allMoves {
			next := current.Clone()
			next.Do(move)
			key := fmt.Sprint(next.A, next.B)
			if _, seen := previous[key]; seen {
				continue
			}
			previous[key] = currentKey
			used[key] = move

			if next.Sorted() {
				moves := []string{}
				for key != startKey {
					moves = append([]string{used[key]}, moves...)
					key = previous[key]
				}
				return moves
			}
			queue = append(queue, next)
		}
	}
	return nil
}

// byChunks envoie les nombres de a vers b par tranches de rangs,
// puis ramène toujours le plus grand de b vers a.
func byChunks(s *stack.Stacks) []string {
	moves := []string{}
	n := len(s.A)

	size := n/5 + 1
	if n > 100 {
		size = n/11 + 1
	}
	pushed := 0

	for len(s.A) > 0 {
		top := s.A[0]
		if top <= pushed {
			s.Do("pb")
			s.Do("rb")
			moves = append(moves, "pb", "rb")
			pushed++
		} else if top <= pushed+size {
			s.Do("pb")
			moves = append(moves, "pb")
			pushed++
		} else {
			s.Do("ra")
			moves = append(moves, "ra")
		}
	}

	for len(s.B) > 0 {
		biggest := 0
		for i := range s.B {
			if s.B[i] > s.B[biggest] {
				biggest = i
			}
		}

		if biggest <= len(s.B)/2 {
			for i := 0; i < biggest; i++ {
				s.Do("rb")
				moves = append(moves, "rb")
			}
		} else {
			for i := 0; i < len(s.B)-biggest; i++ {
				s.Do("rrb")
				moves = append(moves, "rrb")
			}
		}
		s.Do("pa")
		moves = append(moves, "pa")
	}
	return moves
}
