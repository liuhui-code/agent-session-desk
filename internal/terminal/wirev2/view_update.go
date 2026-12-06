package wirev2

import "fmt"

func EncodeViewUpdateRequest(id uint64, binding [16]byte, epoch, seq uint64) ([]byte, error) {
	if epoch == 0 || seq == 0 {
		return nil, controlError("invalid-request")
	}
	data, err := controlPrefix(id, binding, "view_update")
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(data, `,"view_epoch":%d,"seq":%d}`, epoch, seq), nil
}

// EncodedBytes reports this immutable owner's stored JSON size, not physical
// framing bytes. An assembled complete owner is not an incoming wire delta.
func (v *DecodedView) EncodedBytes() int { return len(v.raw) }

func EncodeViewResyncRequest(id uint64, binding [16]byte, epoch, seq uint64) ([]byte, error) {
	if epoch == 0 || seq == 0 {
		return nil, controlError("invalid-request")
	}
	data, err := controlPrefix(id, binding, "view_resync")
	if err != nil {
		return nil, err
	}
	return fmt.Appendf(data, `,"view_epoch":%d,"seq":%d}`, epoch, seq), nil
}
