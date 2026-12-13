// Package layout partitions terminal screen space into rectangular regions
// using a constraint-based solver.
//
// Under the hood, it relies on the [Cassowary constraint solver algorithm] to
// resolve competing size requirements. Each constraint carries a priority, so
// the solver can pick the best trade-off when not every requirement fits.
//
// # How It Works
//
// A [Layout] takes the available area and a list of constraints ([Len], [Ratio],
// [Percent], [Fill], [Min], [Max]) and produces a set of non-overlapping rectangles.
// The solver tries to honour every constraint; when that is impossible it
// relaxes lower-priority ones first.
//
// You are not required to use [Layout] at all. If you prefer manual control,
// you can compute [uv.Rectangle] values yourself with plain arithmetic.
//
// # Acknowledgements
//
// This implementation is heavily based on [Ratatui] source code and
// is roughly 1:1 translation from Rust with some minor API adjustments.
//
// [Cassowary constraint solver algorithm]: https://en.wikipedia.org/wiki/Cassowary_(software)
// [Ratatui]: https://ratatui.rs/
package layout

import (
	"github.com/charmbracelet/ultraviolet/internal/casso"
)

func newElements(variables []casso.Symbol) []element {
	count := len(variables)

	elements := make([]element, 0, count/2+1)

	for i := 0; i < count-count%2; i += 2 {
		s, e := variables[i], variables[i+1]

		elements = append(elements, element{start: s, end: e})
	}

	return elements
}

type element struct {
	start, end casso.Symbol
}

func (e element) empty() casso.Constraint {
	return casso.NewConstraint(casso.EQ, 0, e.end.T(1), e.start.T(-1))
}

func (e element) sizeEqConst(size int) casso.Constraint {
	return casso.NewConstraint(casso.EQ, -float64(size)*floatPrecisionMultiplier, e.end.T(1), e.start.T(-1))
}

func (e element) sizeLTE(size int) casso.Constraint {
	return casso.NewConstraint(casso.LTE, -float64(size)*floatPrecisionMultiplier, e.end.T(1), e.start.T(-1))
}

func (e element) sizeGTE(size int) casso.Constraint {
	return casso.NewConstraint(casso.GTE, -float64(size)*floatPrecisionMultiplier, e.end.T(1), e.start.T(-1))
}

func (e element) sizeEqSize(other element) casso.Constraint {
	return casso.NewConstraint(casso.EQ, 0, e.end.T(1), e.start.T(-1), other.end.T(-1), other.start.T(1))
}

func (e element) sizeEqScaledSize(other element, f float64) casso.Constraint {
	return casso.NewConstraint(casso.EQ, 0, e.end.T(1), e.start.T(-1), other.end.T(-f), other.start.T(f))
}

func (e element) sizeEqDouble(other element) casso.Constraint {
	return casso.NewConstraint(casso.EQ, 0, e.end.T(1), e.start.T(-1), other.end.T(-2), other.start.T(2))
}

func combinations(n, k int) [][]int {
	combs := binomial(n, k)
	data := make([][]int, combs)
	if len(data) == 0 {
		return nil
	}

	data[0] = make([]int, k)
	for i := range data[0] {
		data[0][i] = i
	}

	for i := 1; i < combs; i++ {
		next := make([]int, k)
		copy(next, data[i-1])
		nextCombination(next, n, k)
		data[i] = next
	}

	return data
}

func nextCombination(s []int, n, k int) {
	for j := k - 1; j >= 0; j-- {
		if s[j] == n+j-k {
			continue
		}

		s[j]++

		for l := j + 1; l < k; l++ {
			s[l] = s[j] + l - j
		}

		break
	}
}

func binomial(n, k int) int {
	if n < 0 || k < 0 {
		panic("layout: binomial: negative input")
	}

	if n < k {
		return 0
	}

	// (n,k) = (n, n-k)
	if k > n/2 {
		k = n - k
	}

	b := 1
	for i := 1; i <= k; i++ {
		b = (n - k + i) * b / i
	}

	return b
}
