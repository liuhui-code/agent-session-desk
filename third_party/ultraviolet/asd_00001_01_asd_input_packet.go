package uv

// The Windows producer reuses its serialization buffer after channel handoff.
// A channel send transfers a slice header, not ownership of its backing array.
func inputPacket(data []byte) []byte { return append([]byte(nil), data...) }
