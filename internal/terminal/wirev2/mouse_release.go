package wirev2

import "unsafe"

// ReserveMouseRelease owns one future <=4KiB frame before its press is admitted.
// Encode only after a real matching release; no input or request ID is invented.
func ReserveMouseRelease(budget *ViewBudget) (*OutgoingInput, error) {
	return reserveReleaseFrame(budget)
}

func reserveReleaseFrame(budget *ViewBudget) (*OutgoingInput, error) {
	const capacity = 4096
	cost := uint64(capacity) + uint64(unsafe.Sizeof(OutgoingInput{}))
	if budget == nil || !budget.acquire(cost) {
		return nil, inputError("budget-limit")
	}
	return &OutgoingInput{data: make([]byte, 0, capacity), budget: budget, charge: cost}, nil
}
func EncodeMouseRelease(i *OutgoingInput, id uint64, binding [16]byte, m MouseCommand, epoch, seq uint64) error {
	if i == nil || i.charge == 0 || len(i.data) != 0 || cap(i.data) != 4096 || i.assigned || binding == [16]byte{} || m.Action != MouseRelease || !m.valid(id) || epoch == 0 || seq == 0 {
		return inputError("mouse-release-owner")
	}
	var storage [256]byte
	suffix := mouseSuffix(storage[:0], m, epoch, seq)
	fillInput(i, id, binding, "mouse", "", suffix)
	return nil
}
