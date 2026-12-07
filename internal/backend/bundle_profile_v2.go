//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§6.7/§6.8/§6.9/§6.10/§9.
const selectedPSMuxHash = "cabb0636b9937fa40aeca3ab32744c8420a079c838db2fc746e254985298471a"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
