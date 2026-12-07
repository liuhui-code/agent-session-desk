//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.12/§6.13/§6.14/§6.15/§6.16/§6.17/§9.
const selectedPSMuxHash = "6de20dab815b67c6c380722918bcc575e483168bf5356cbf3decf43968df83fe"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
