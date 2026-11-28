package session

import "testing"

func TestScreenRangeAcceptsInclusiveLimitsAndRejectsUnboundedCoordinates(t *testing.T) {
	for _, p := range [][2]int{{0, 0}, {-1, -1}, {-2000, -1}, {0, 1999}, {-1000, 999}} {
		if err := ValidateScreenRange(p[0], p[1]); err != nil {
			t.Fatalf("valid range %v: %v", p, err)
		}
	}
	for _, p := range [][2]int{{-2001, -1}, {0, 2000}, {-2000, 0}, {1, 0}, {-1, -2}, {-int(^uint(0)>>1) - 1, int(^uint(0) >> 1)}} {
		if err := ValidateScreenRange(p[0], p[1]); err == nil {
			t.Fatalf("invalid range accepted: %v", p)
		}
	}
}
