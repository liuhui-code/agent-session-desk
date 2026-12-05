package wirev2

import (
	"bytes"
	"encoding/json"
	"math"
	"testing"
	"unsafe"
)

func TestCopyReleaseKeepsOriginalGestureAndFinalSignedCellAtFullQuota(t *testing.T) {
	budget := new(ViewBudget)
	release, e := ReserveCopyRelease(budget)
	if e != nil {
		t.Fatal(e)
	}
	defer release.Release()
	pressure := budget.Reserve(MaxJSONBudget - budget.Used() - uint64(unsafe.Sizeof(ViewLease{})))
	if pressure == nil || budget.Used() != MaxJSONBudget {
		t.Fatal("isolated pressure not full")
	}
	defer pressure.Release()
	c := CopyCommand{Action: CopyPointerUp, Gesture: math.MaxUint64 - 1, X: -500, Y: 199}
	if e = EncodeCopyRelease(release, math.MaxUint64, [16]byte{1}, c, math.MaxUint64, math.MaxUint64); e != nil {
		t.Fatal(e)
	}
	if e = release.AssignSequence(math.MaxUint64); e != nil {
		t.Fatal(e)
	}
	var q struct {
		Gesture uint64 `json:"copy_gesture"`
		X       int16  `json:"copy_x"`
		Y       int16  `json:"copy_y"`
	}
	if e = json.Unmarshal(release.Bytes(), &q); e != nil {
		t.Fatal(e)
	}
	if q.Gesture != c.Gesture || q.X != c.X || q.Y != c.Y || len(release.Bytes()) > 4096 {
		t.Fatal("gesture/final cell changed")
	}
	before := append([]byte(nil), release.Bytes()...)
	if e = EncodeCopyRelease(release, math.MaxUint64, [16]byte{1}, c, 1, 2); e == nil || !bytes.Equal(before, release.Bytes()) {
		t.Fatal("release reused or changed")
	}
}

func TestCopyReleaseInvalidIntentDoesNotConsumeFutureFrame(t *testing.T) {
	budget := new(ViewBudget)
	release, e := ReserveCopyRelease(budget)
	if e != nil {
		t.Fatal(e)
	}
	for _, c := range []CopyCommand{{Action: CopyPointerDown, Gesture: 7}, {Action: CopyPointerUp}, {Action: CopyPointerUp, Gesture: 8}, {Action: CopyPointerUp, Gesture: 1, X: 500}} {
		if e = EncodeCopyRelease(release, 7, [16]byte{1}, c, 1, 2); e == nil || len(release.Bytes()) != 0 {
			t.Fatal("invalid attempt consumed or filled release")
		}
	}
	if e = EncodeCopyRelease(release, 7, [16]byte{1}, CopyCommand{Action: CopyPointerUp, Gesture: 1, X: 499, Y: -200}, 1, 2); e != nil {
		t.Fatal(e)
	}
	release.Release()
	if budget.Used() != 0 {
		t.Fatal("release owner leaked")
	}
}
