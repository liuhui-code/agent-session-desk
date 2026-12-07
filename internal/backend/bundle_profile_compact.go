//go:build compactruntime && !transportv2runtime

package backend

// Isolated compact-runtime packages have a different updater compatibility
// contract. Program-only updates/rollback may not cross this boundary.
const selectedPSMuxHash = compactPSMuxHash

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = false
