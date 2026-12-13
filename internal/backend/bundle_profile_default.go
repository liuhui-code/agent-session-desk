//go:build !compactruntime && !transportv2runtime

package backend

// Ordinary builds select the fixed v2 runtime (ADR-0098). Existing installs
// require a full package; program-only updates cannot cross runtime contracts.
const selectedPSMuxHash = transportV2PSMuxHash

// Capability absence retains legacy compatibility; invalid v2 offers fail.
const selectedV2Transport = true
