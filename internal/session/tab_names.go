package session

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// TabNames is a streaming high-water mark, not a Session identity or a lease.
type TabNames struct{ Last uint64 }

func (n *TabNames) Observe(name string) {
	text, ok := strings.CutPrefix(name, "tab_")
	if !ok {
		return
	}
	v, err := strconv.ParseUint(text, 10, 64)
	if err == nil && v > 0 && strconv.FormatUint(v, 10) == text {
		n.Last = max(n.Last, v)
	}
}
func (n TabNames) Next() (string, error) {
	if n.Last == math.MaxUint64 {
		return "", fmt.Errorf("automatic tab names exhausted; choose a name")
	}
	return "tab_" + strconv.FormatUint(n.Last+1, 10), nil
}
