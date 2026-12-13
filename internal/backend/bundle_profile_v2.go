//go:build transportv2runtime

package backend

// Retained explicit v2 profile uses the same fixed artifact as ordinary builds.
// Source and provenance are linked from ADR-0097 §6.33 and ADR-0098.
const selectedPSMuxHash = transportV2PSMuxHash

// Ordinary and explicitly tagged builds exercise the same v2 entry.
const selectedV2Transport = true
