//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§6.7/§6.8/§9.
const selectedPSMuxHash = "d5af5d754ec74c476afd265194293c4fd3a60f7b1d6519bd3fb03b32c5d7a842"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
