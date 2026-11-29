package stack

import "testing"

func equal(x, y []int) bool {
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

func TestDo(t *testing.T) {
	tests := []struct {
		name  string
		a, b  []int
		moves []string
		wantA []int
		wantB []int
	}{
		{"sa", []int{2, 1, 3}, nil, []string{"sa"}, []int{1, 2, 3}, nil},
		{"ra", []int{1, 2, 3}, nil, []string{"ra"}, []int{2, 3, 1}, nil},
		{"rra", []int{1, 2, 3}, nil, []string{"rra"}, []int{3, 1, 2}, nil},
		{"pb", []int{1, 2, 3}, nil, []string{"pb", "pb"}, []int{3}, []int{2, 1}},
		{"pa", []int{3}, []int{2, 1}, []string{"pa"}, []int{2, 3}, []int{1}},
		{"ss", []int{2, 1}, []int{4, 3}, []string{"ss"}, []int{1, 2}, []int{3, 4}},
		{"rr", []int{1, 2, 3}, []int{4, 5, 6}, []string{"rr"}, []int{2, 3, 1}, []int{5, 6, 4}},
		{"rrr", []int{1, 2, 3}, []int{4, 5, 6}, []string{"rrr"}, []int{3, 1, 2}, []int{6, 4, 5}},
		{"empty stacks", nil, nil, []string{"pa", "pb", "sa", "ra", "rra"}, nil, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Stacks{A: append([]int{}, tt.a...), B: append([]int{}, tt.b...)}
			for _, m := range tt.moves {
				if !s.Do(m) {
					t.Fatalf("instruction %q refused", m)
				}
			}
			if !equal(s.A, tt.wantA) || !equal(s.B, tt.wantB) {
				t.Errorf("got a=%v b=%v, want a=%v b=%v", s.A, s.B, tt.wantA, tt.wantB)
			}
		})
	}
}

func TestDoUnknownInstruction(t *testing.T) {
	s := New([]int{1, 2})
	for _, m := range []string{"", "xx", "SA", "sa ", "pc"} {
		if s.Do(m) {
			t.Errorf("instruction %q should be refused", m)
		}
	}
}

func TestSorted(t *testing.T) {
	if !New([]int{1, 2, 3}).Sorted() {
		t.Error("[1 2 3] should be sorted")
	}
	if New([]int{2, 1, 3}).Sorted() {
		t.Error("[2 1 3] should not be sorted")
	}
	if (&Stacks{A: []int{1, 2}, B: []int{3}}).Sorted() {
		t.Error("b is not empty, should not be sorted")
	}
}
