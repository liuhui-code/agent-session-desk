//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This explicit acceptance profile exercises v2 through ordinary OpenTerminal.
// Source and cross-build evidence are linked from ADR-0097 §6.12/§6.13/§6.14/§6.15/§6.16/§6.17/§6.18/§6.19/§6.20/§6.21/§6.22/§6.23/§6.24/§6.25/§6.26/§6.27/§6.28/§6.29/§6.30/§9.
const selectedPSMuxHash = "0318135b03ae44871cba91bc79c7baa46802169c6d6b2d9ed2831237639ecc80"

// Normal OpenTerminal policy for this runtime profile; production promotion
// remains gated by ADR-0097 native Windows acceptance.
const selectedV2Transport = true
