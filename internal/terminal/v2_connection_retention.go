package terminal

// RetainOnTabSwitch opts the persistent validating stream into bounded UI
// retention. The original Session/Run binding stays immutable until close.
func (*PSMuxV2Connection) RetainOnTabSwitch() bool { return true }
