//go:build !compactruntime && !transportv2runtime

package backend

// Normal releases retain their accepted runtime contract. Protocol negotiation
// works with both profiles; a runtime change requires an explicit full package.
const selectedPSMuxHash = legacyPSMuxHash

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = false
