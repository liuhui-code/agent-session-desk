package wirev2

import "io"

// ViewDecoder combines funded record framing with strict typed admission. A
// frozen authenticated scope grants no input/ACK or delta-application right.
// One reader; Close after reads end. Non-view Message.Data is a read-only borrow
// until the next Next or Close, not another durable raw message owner.
type ViewDecoder struct {
	wire    Decoder
	owned   *OwnedDecoder
	scope   ViewScope
	pending *OwnedMessage
	err     error
}

func NewViewDecoder(scope ViewScope, budget *ViewBudget) *ViewDecoder {
	d := &ViewDecoder{scope: scope}
	d.owned, d.err = d.wire.Owned(budget)
	return d
}
func (d *ViewDecoder) Close() {
	d.pending.Release()
	d.pending = nil
	if d.owned != nil {
		d.owned.Close()
	} else {
		d.wire.Close()
	}
}
func (d *ViewDecoder) Next(r io.Reader) (Message, *DecodedView, error) {
	d.pending.Release()
	d.pending = nil
	if d.err != nil {
		return Message{}, nil, d.err
	}
	owner, err := d.owned.Next(r)
	if err != nil {
		return Message{}, nil, err
	}
	m := owner.Borrow()
	if m.Kind == View {
		v, err := owner.View(d.scope)
		if err != nil {
			d.owned.Fail(err)
			return Message{}, nil, err
		}
		m.Data = nil
		return m, v, nil
	}
	if _, err = InspectJSON(m.Kind, m.Data); err != nil {
		owner.Release()
		d.owned.Fail(err)
		return Message{}, nil, err
	}
	d.pending = owner
	return m, nil, nil
}
