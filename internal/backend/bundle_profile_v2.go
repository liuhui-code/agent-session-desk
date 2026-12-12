//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.12/§6.13/§6.14/§6.15/§6.16/§6.17/§6.18/§9.
const selectedPSMuxHash = "1a060e04ccc175358f7fe74238455c04f44acbb31741aa960dc7fd907e5e35b0"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
