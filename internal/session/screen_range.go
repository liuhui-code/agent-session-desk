package session

import "fmt"

// MaxScreenRangeLines bounds one explicit capture; coordinates are relative to
// the current screen top, not stable output-stream positions.
const MaxScreenRangeLines = 2000

func ValidateScreenRange(start, end int) error {
	if start < -MaxScreenRangeLines || end >= MaxScreenRangeLines || start > end || end-start >= MaxScreenRangeLines {
		return fmt.Errorf("screen range requires ordered inclusive endpoints within -2000..1999 and at most 2000 rows")
	}
	return nil
}
