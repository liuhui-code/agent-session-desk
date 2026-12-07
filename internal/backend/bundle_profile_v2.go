//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§6.7/§6.8/§6.9/§9.
const selectedPSMuxHash = "f8113b02c9911f00219fe4a45f7bb83e7139341357583e8d3975d5306a2ff16c"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
