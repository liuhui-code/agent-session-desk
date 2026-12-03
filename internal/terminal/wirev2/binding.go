package wirev2

// Binding is owned serially by one endpoint loop. It validates handshake
// ordering; it is not an authenticator, credit supervisor or input permission.
type Binding struct {
	request    BindRequest
	scope      ViewScope
	phase      uint8
	cols, rows uint16
}

const (
	bindNew uint8 = iota
	bindRequested
	bindBound
	bindBaseline
	bindFailed
)

func NewBinding(r BindRequest, offered Features) (*Binding, error) {
	if !validBindRequest(r) || !offered.Supports(r.Features) {
		return nil, bindError("invalid-request")
	}
	return &Binding{request: r}, nil
}
func (b *Binding) Begin() ([]byte, error) {
	if b.phase != bindNew {
		return nil, b.fail("unexpected-request")
	}
	data, e := EncodeBindRequest(b.request)
	if e != nil {
		b.Close()
		return nil, e
	}
	b.phase = bindRequested
	return data, nil
}
func (b *Binding) AcceptBound(data []byte) error {
	if b.phase != bindRequested {
		return b.fail("unexpected-bound")
	}
	ack, e := DecodeBound(data)
	if e != nil {
		b.Close()
		return e
	}
	if ack.RequestID != b.request.RequestID || ack.Features != b.request.Features || ack.Scope.Session != b.request.Session || ack.Scope.PaneID != b.request.PaneID {
		return b.fail("request-mismatch")
	}
	b.scope = ack.Scope
	b.cols, b.rows = ack.Cols, ack.Rows
	b.phase = bindBound
	return nil
}
func (b *Binding) ExpectedScope() (ViewScope, bool) {
	return b.scope, b.phase == bindBound || b.phase == bindBaseline
}

// AcceptInitialView borrows an already validated owner. The caller must still
// release it, even on refusal. Geometry and a full checkpoint are mandatory;
// input readiness additionally needs local Run/deletion guards and credits.
func (b *Binding) AcceptInitialView(v *DecodedView) error {
	if b.phase != bindBound || v == nil {
		return b.fail("initial-view-order")
	}
	h := v.Header()
	if h.Scope != b.scope || h.Delta || h.Cols != b.cols || h.Rows != b.rows {
		return b.fail("initial-view-mismatch")
	}
	b.phase = bindBaseline
	return nil
}
func (b *Binding) BaselineReady() bool      { return b.phase == bindBaseline }
func (b *Binding) Close()                   { b.phase = bindFailed; b.scope = ViewScope{} }
func (b *Binding) fail(reason string) error { b.Close(); return bindError(reason) }
