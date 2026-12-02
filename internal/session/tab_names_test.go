package session

import (
	"math"
	"testing"
)

func TestTabNamesUseCanonicalNumericHighWaterMark(t *testing.T) {
	n := TabNames{}
	for _, name := range []string{"other", "tab_1", "tab_10", "tab_2", "tab_01", "tab_0", "tab_-5", "tab_5x"} {
		n.Observe(name)
	}
	name, err := n.Next()
	if err != nil || name != "tab_11" {
		t.Fatal(name, err)
	}
	n.Last = math.MaxUint64
	if _, err = n.Next(); err == nil {
		t.Fatal("automatic name wrapped")
	}
}
