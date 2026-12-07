//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§6.7/§9.
const selectedPSMuxHash = "7dcfe3d0031ce4a0f916d923209422eae067d18adb23b817d4161eef38f90260"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
