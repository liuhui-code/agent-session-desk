package terminal

// ViewTarget is local workbench authority. Wire pane/binding identity cannot
// create it. A deletion generation belongs to this binding, not every session.
type ViewTarget struct {
	SessionID, RunID               string
	Generation, DeletionGeneration uint64
}
type ViewTargetConnection interface {
	BindViewTarget(ViewTarget) error
	ApplyViewTarget(Screen, ViewTarget) error
	RevokeViewTarget()
}
type FrameIdentity struct {
	Binding         [16]byte
	Epoch, Sequence uint64
}

func (s Screen) FrameIdentity() (FrameIdentity, bool) {
	if s.owner == nil || s.readOnly {
		return FrameIdentity{}, false
	}
	s.owner.mu.Lock()
	defer s.owner.mu.Unlock()
	return s.owner.frame, s.owner.live && s.owner.refs > 0
}
