package stack

// Stacks contient les piles a et b. Le début de la liste est le haut de la pile.
type Stacks struct {
	A []int
	B []int
}

func New(a []int) *Stacks {
	return &Stacks{A: append([]int{}, a...)}
}

func (s *Stacks) Clone() *Stacks {
	return &Stacks{A: append([]int{}, s.A...), B: append([]int{}, s.B...)}
}

// Do exécute une instruction. Elle renvoie false si l'instruction n'existe pas.
func (s *Stacks) Do(instruction string) bool {
	switch instruction {
	case "pa":
		push(&s.B, &s.A)
	case "pb":
		push(&s.A, &s.B)
	case "sa":
		swap(s.A)
	case "sb":
		swap(s.B)
	case "ss":
		swap(s.A)
		swap(s.B)
	case "ra":
		rotate(s.A)
	case "rb":
		rotate(s.B)
	case "rr":
		rotate(s.A)
		rotate(s.B)
	case "rra":
		reverseRotate(s.A)
	case "rrb":
		reverseRotate(s.B)
	case "rrr":
		reverseRotate(s.A)
		reverseRotate(s.B)
	default:
		return false
	}
	return true
}

// Sorted renvoie true si a est triée par ordre croissant et b est vide.
func (s *Stacks) Sorted() bool {
	for i := 1; i < len(s.A); i++ {
		if s.A[i-1] > s.A[i] {
			return false
		}
	}
	return len(s.B) == 0
}

// push déplace le premier élément de from au-dessus de to.
func push(from, to *[]int) {
	if len(*from) == 0 {
		return
	}
	*to = append([]int{(*from)[0]}, *to...)
	*from = (*from)[1:]
}

func swap(s []int) {
	if len(s) < 2 {
		return
	}
	s[0], s[1] = s[1], s[0]
}

// rotate : le premier élément devient le dernier.
func rotate(s []int) {
	if len(s) < 2 {
		return
	}
	first := s[0]
	copy(s, s[1:])
	s[len(s)-1] = first
}

// reverseRotate : le dernier élément devient le premier.
func reverseRotate(s []int) {
	if len(s) < 2 {
		return
	}
	last := s[len(s)-1]
	copy(s[1:], s)
	s[0] = last
}
