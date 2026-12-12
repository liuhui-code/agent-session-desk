//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.12/§6.13/§6.14/§6.15/§6.16/§6.17/§6.18/§6.19/§6.20/§9.
const selectedPSMuxHash = "372493febd5d7177141e54c90508e8648f2f8e94b50f7bdc2fcb56c8c3317a09"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
