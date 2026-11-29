package solver

import (
	"math/rand"
	"testing"

	"push-swap/internal/stack"
)

// solveAndCheck rejoue les instructions et vérifie que la pile est triée.
func solveAndCheck(t *testing.T, numbers []int) []string {
	t.Helper()
	moves := Solve(numbers)
	s := stack.New(numbers)
	for _, m := range moves {
		if !s.Do(m) {
			t.Fatalf("unknown instruction %q", m)
		}
	}
	if !s.Sorted() {
		t.Fatalf("not sorted for %v: a=%v b=%v", numbers, s.A, s.B)
	}
	return moves
}

func TestSolveSmall(t *testing.T) {
	tests := [][]int{
		nil,
		{1},
		{1, 2, 3},
		{2, 1},
		{3, 2, 1},
		{2, 1, 3, 6, 5, 8},
		{4, 67, 3, 87, 23},
		{48213, 48209, 48215, 48210, 48212, 48211},
		{-5, 10, 0, -20, 7},
	}
	for _, numbers := range tests {
		solveAndCheck(t, numbers)
	}
}

func TestSolveShortest(t *testing.T) {
	if got := len(solveAndCheck(t, []int{1, 2, 3})); got != 0 {
		t.Errorf("sorted list: got %d moves, want 0", got)
	}
	if got := len(solveAndCheck(t, []int{2, 1, 3})); got != 1 {
		t.Errorf("[2 1 3]: got %d moves, want 1", got)
	}
	if got := len(solveAndCheck(t, []int{2, 3, 1})); got != 1 {
		t.Errorf("[2 3 1]: got %d moves, want 1", got)
	}
}

func TestSolveRandom(t *testing.T) {
	for _, size := range []int{7, 10, 50, 100, 500} {
		numbers := rand.Perm(size)
		moves := solveAndCheck(t, numbers)
		t.Logf("%d numbers: %d moves", size, len(moves))
	}
}

func TestSolveLimits(t *testing.T) {
	if got := len(solveAndCheck(t, rand.Perm(100))); got > 2000 {
		t.Errorf("100 numbers: %d moves, too many", got)
	}
	if got := len(solveAndCheck(t, rand.Perm(500))); got > 10000 {
		t.Errorf("500 numbers: %d moves, too many", got)
	}
}
