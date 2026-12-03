package wirev2

import "io"

// ViewDecoder combines record framing with strict typed view admission. The
// frozen scope must be supplied by the authenticated endpoint. Other message
// kinds have structural JSON checks only; their schema and binding validation
// remain the endpoint's responsibility. No successful call grants input/ACK
// permission or applies a delta to an existing screen.
type ViewDecoder struct {
	wire   Decoder
	scope  ViewScope
	budget *ViewBudget
}

func NewViewDecoder(scope ViewScope, budget *ViewBudget) *ViewDecoder {
	return &ViewDecoder{scope: scope, budget: budget}
}

// Next returns either a typed view owner or a non-view Message. For a view,
// Message.Data is nil: the temporary assembly is not retained by this API.
func (d *ViewDecoder) Next(r io.Reader) (Message, *DecodedView, error) {
	m, err := d.wire.Next(r)
	if err != nil {
		return Message{}, nil, err
	}
	if m.Kind == View {
		v, err := DecodeView(m.Data, d.scope, d.budget)
		if err != nil {
			d.wire.fail(err)
			return Message{}, nil, err
		}
		m.Data = nil
		return m, v, nil
	}
	if _, err := InspectJSON(m.Kind, m.Data); err != nil {
		d.wire.fail(err)
		return Message{}, nil, err
	}
	return m, nil, nil
}
