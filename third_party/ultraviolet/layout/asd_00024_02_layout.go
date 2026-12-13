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
	"fmt"
	"github.com/charmbracelet/ultraviolet/internal/casso"
)

// configureFillConstraints ensures that every [Fill] (and, outside legacy mode,
// every [Min]) segment grows proportionally to its scaling factor, so that
// remaining space is shared according to the declared weights.
//
//	[Fill(1), Fill(1)]
//	┌──────┐┌──────┐
//	│abcdef││abcdef│
//	└──────┘└──────┘
//
//	[Fill(1), Fill(2)]
//	┌──────┐┌────────────┐
//	│abcdef││abcdefabcdef│
//	└──────┘└────────────┘
//
//	size == base_element * scaling_factor
func configureFillConstraints(
	s *casso.Solver,
	segments []element,
	constraints []Constraint,
	flex Flex,
) error {
	var (
		validConstraints []Constraint
		validSegments    []element
	)

	for i := 0; i < min(len(constraints), len(segments)); i++ {
		c := constraints[i]
		seg := segments[i]

		switch c.(type) {
		case Fill, Min:
			if _, ok := c.(Min); ok && flex == FlexLegacy {
				continue
			}

			validConstraints = append(validConstraints, c)
			validSegments = append(validSegments, seg)
		}
	}

	for _, indices := range combinations(len(validConstraints), 2) {
		i, j := indices[0], indices[1]

		leftConstraint := validConstraints[i]
		leftSegment := validSegments[i]

		rightConstraint := validConstraints[j]
		rightSegment := validSegments[j]

		getScalingFactor := func(c Constraint) float64 {
			var scalingFactor float64

			switch c := c.(type) {
			case Fill:
				scale := float64(c)

				scalingFactor = 1e-6
				scalingFactor = max(scalingFactor, scale)

			case Min:
				scalingFactor = 1
			}

			return scalingFactor
		}

		leftScalingFactor := getScalingFactor(leftConstraint)
		rightScalingFactor := getScalingFactor(rightConstraint)

		c := casso.NewConstraint(casso.EQ, 0,
			leftSegment.end.T(rightScalingFactor),
			leftSegment.start.T(-rightScalingFactor),
			rightSegment.end.T(-leftScalingFactor),
			rightSegment.start.T(leftScalingFactor),
		)

		if _, err := s.Add(grow, c); err != nil {
			return fmt.Errorf("add constraint: %w", err)
		}
	}

	return nil
}

func configureConstraints(
	s *casso.Solver,
	area element,
	segments []element,
	constraints []Constraint,
	flex Flex,
) error {
	for i := 0; i < min(len(constraints), len(segments)); i++ {
		constraint := constraints[i]
		segment := segments[i]

		switch constraint := constraint.(type) {
		case Max:
			size := int(constraint)

			if _, err := s.Add(maxSizeLTE, segment.sizeLTE(size)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(maxSizeEq, segment.sizeEqConst(size)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

		case Min:
			size := int(constraint)

			if _, err := s.Add(minSizeGTE, segment.sizeGTE(size)); err != nil {
				return fmt.Errorf("add has min size constraint: %w", err)
			}

			if flex == FlexLegacy {
				if _, err := s.Add(minSizeEq, segment.sizeEqConst(size)); err != nil {
					return fmt.Errorf("add has size constraint: %w", err)
				}
			} else {
				if _, err := s.Add(fillGrow, segment.sizeEqSize(area)); err != nil {
					return fmt.Errorf("add has size constraint: %w", err)
				}
			}

		case Len:
			length := int(constraint)

			if _, err := s.Add(lengthSizeEq, segment.sizeEqConst(length)); err != nil {
				return fmt.Errorf("add has int size constraint: %w", err)
			}

		case Percent:
			f := float64(constraint) / 100

			if _, err := s.Add(percentSizeEq, segment.sizeEqScaledSize(area, f)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}

		case Ratio:
			f := float64(constraint.Num) / float64(max(1, constraint.Den))

			if _, err := s.Add(ratioSizeEq, segment.sizeEqScaledSize(area, f)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}

		case Fill:
			if _, err := s.Add(fillGrow, segment.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}
	}

	return nil
}

func configureFlexConstraints(
	s *casso.Solver,
	area element,
	spacers []element,
	flex Flex,
	spacing int,
) error {
	var spacersExceptFirstAndLast []element

	if len(spacers) > 2 {
		spacersExceptFirstAndLast = spacers[1 : len(spacers)-1]
	}

	switch flex {
	case FlexLegacy:
		for _, sp := range spacersExceptFirstAndLast {
			if _, err := s.Add(spacerSizeEq, sp.sizeEqConst(spacing)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		if len(spacers) >= 2 {
			first, last := spacers[0], spacers[len(spacers)-1]

			if _, err := s.Add(required-weak, first.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(required-weak, last.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

	case FlexSpaceEvenly:
		for _, indices := range combinations(len(spacers), 2) {
			i, j := indices[0], indices[1]

			left, right := spacers[i], spacers[j]

			if _, err := s.Add(spacerSizeEq, left.sizeEqSize(right)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		for _, sp := range spacers {
			if _, err := s.Add(spacerSizeEq, sp.sizeGTE(spacing)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(spaceGrow, sp.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

	case FlexSpaceAround:
		if len(spacers) <= 2 {
			for _, indices := range combinations(len(spacers), 2) {
				i, j := indices[0], indices[1]

				left, right := spacers[i], spacers[j]

				if _, err := s.Add(spacerSizeEq, left.sizeEqSize(right)); err != nil {
					return fmt.Errorf("add has size constraint: %w", err)
				}
			}

			for _, sp := range spacers {
				if _, err := s.Add(spacerSizeEq, sp.sizeGTE(spacing)); err != nil {
					return fmt.Errorf("add constraints: %w", err)
				}

				if _, err := s.Add(spaceGrow, sp.sizeEqSize(area)); err != nil {
					return fmt.Errorf("add constraints: %w", err)
				}
			}
		} else {
			first, rest := spacers[0], spacers[1:]
			last, middle := rest[len(rest)-1], rest[:len(rest)-1]

			for _, indices := range combinations(len(middle), 2) {
				i, j := indices[0], indices[1]

				left, right := middle[i], middle[j]

				if _, err := s.Add(spacerSizeEq, left.sizeEqSize(right)); err != nil {
					return fmt.Errorf("add has size constraint: %w", err)
				}
			}

			if len(middle) > 0 {
				firstMiddle := middle[0]

				for _, e := range []element{first, last} {
					if _, err := s.Add(spacerSizeEq, firstMiddle.sizeEqDouble(e)); err != nil {
						return fmt.Errorf("add has double size constraint: %w", err)
					}
				}
			}

			for _, sp := range spacers {
				if _, err := s.Add(spacerSizeEq, sp.sizeGTE(spacing)); err != nil {
					return fmt.Errorf("add has min size constraint: %w", err)
				}

				if _, err := s.Add(spaceGrow, sp.sizeEqSize(area)); err != nil {
					return fmt.Errorf("add has size constraint: %w", err)
				}
			}
		}

	case FlexSpaceBetween:
		for _, indices := range combinations(len(spacersExceptFirstAndLast), 2) {
			i, j := indices[0], indices[1]

			left, right := spacersExceptFirstAndLast[i], spacersExceptFirstAndLast[j]

			if _, err := s.Add(spacerSizeEq, left.sizeEqSize(right)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		for _, sp := range spacersExceptFirstAndLast {
			if _, err := s.Add(spacerSizeEq, sp.sizeGTE(spacing)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(spaceGrow, sp.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

		if len(spacers) >= 2 {
			first, last := spacers[0], spacers[len(spacers)-1]

			if _, err := s.Add(required-weak, first.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(required-weak, last.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

	case FlexStart:
		for _, sp := range spacersExceptFirstAndLast {
			if _, err := s.Add(spacerSizeEq, sp.sizeEqConst(spacing)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		if len(spacers) >= 2 {
			first := spacers[0]
			last := spacers[len(spacers)-1]

			if _, err := s.Add(required-weak, first.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(grow, last.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

	case FlexCenter:
		for _, sp := range spacersExceptFirstAndLast {
			if _, err := s.Add(spacerSizeEq, sp.sizeEqConst(spacing)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		if len(spacers) >= 2 {
			first, last := spacers[0], spacers[len(spacers)-1]

			if _, err := s.Add(grow, first.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(grow, last.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(spacerSizeEq, first.sizeEqSize(last)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}

	case FlexEnd:
		for _, sp := range spacersExceptFirstAndLast {
			if _, err := s.Add(spacerSizeEq, sp.sizeEqConst(spacing)); err != nil {
				return fmt.Errorf("add has size constraint: %w", err)
			}
		}

		if len(spacers) >= 2 {
			first := spacers[0]
			last := spacers[len(spacers)-1]

			if _, err := s.Add(required-weak, last.empty()); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}

			if _, err := s.Add(grow, first.sizeEqSize(area)); err != nil {
				return fmt.Errorf("add constraints: %w", err)
			}
		}
	}

	return nil
}

func configureVariableConstraints(
	s *casso.Solver,
	variables []casso.Symbol,
) error {
	// 	┌────┬───────────────────┬────┬─────variables─────┬────┬───────────────────┬────┐
	// 	│    │                   │    │                   │    │                   │    │
	// 	v    v                   v    v                   v    v                   v    v
	// 	┌   ┐┌──────────────────┐┌   ┐┌──────────────────┐┌   ┐┌──────────────────┐┌   ┐
	// 	     │     Max(20)      │     │      Max(20)     │     │      Max(20)     │
	// 	└   ┘└──────────────────┘└   ┘└──────────────────┘└   ┘└──────────────────┘└   ┘
	// 	^    ^                   ^    ^                   ^    ^                   ^    ^
	// 	└v0  └v1                 └v2  └v3                 └v4  └v5                 └v6  └v7

	variables = variables[1:]

	count := len(variables)

	for i := 0; i < count-count%2; i += 2 {
		left, right := variables[i], variables[i+1]

		if _, err := s.Add(required, casso.NewConstraint(casso.LTE, 0, left.T(1), right.T(-1))); err != nil {
			return fmt.Errorf("add constraint: %w", err)
		}
	}

	return nil
}

func configureVariableInAreaConstraints(
	s *casso.Solver,
	variables []casso.Symbol,
	area element,
) error {
	for _, v := range variables {
		if _, err := s.Add(required, casso.NewConstraint(casso.GTE, 0, v.T(1), area.start.T(-1))); err != nil {
			return fmt.Errorf("add start constraint: %w", err)
		}

		if _, err := s.Add(required, casso.NewConstraint(casso.LTE, 0, v.T(1), area.end.T(-1))); err != nil {
			return fmt.Errorf("add end constraint: %w", err)
		}
	}

	return nil
}

func configureArea(
	s *casso.Solver,
	area element,
	areaStart, areaEnd float64,
) error {
	if _, err := s.Add(required, casso.NewConstraint(casso.EQ, -areaStart, area.start.T(1))); err != nil {
		return fmt.Errorf("add start constraint: %w", err)
	}

	if _, err := s.Add(required, casso.NewConstraint(casso.EQ, -areaEnd, area.end.T(1))); err != nil {
		return fmt.Errorf("add end constraint: %w", err)
	}

	return nil
}
