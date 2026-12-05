package wirev2

// ReserveCopyRelease pays one future record before accepting the originating
// copy gesture. Its existence does not grant pointer capability or host rights.
func ReserveCopyRelease(budget *ViewBudget) (*OutgoingInput, error) {
	return reserveReleaseFrame(budget)
}

// EncodeCopyRelease consumes the prepaid empty frame only for a real release or explicit cancellation
// carrying its original gesture. It never invents a release after revocation.
func EncodeCopyRelease(i *OutgoingInput, id uint64, binding [16]byte, c CopyCommand, epoch, seq uint64) error {
	if i == nil || i.charge == 0 || len(i.data) != 0 || cap(i.data) != 4096 || i.assigned || binding == [16]byte{} || (c.Action != CopyPointerUp && c.Action != CopyPointerCancel) || !validCopyIdentity(id, c, epoch, seq) {
		return inputError("copy-release-owner")
	}
	var storage [256]byte
	suffix := copySuffix(storage[:0], c, epoch, seq)
	fillInput(i, id, binding, "copy", "", suffix)
	return nil
}
