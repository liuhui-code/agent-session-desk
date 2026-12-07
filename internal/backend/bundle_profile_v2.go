//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This tag selects its updater/runtime identity, not the default v2 transport.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§9.
const selectedPSMuxHash = "4edd1a30969c006ee9545a62e019e5dd547f01b964d3da4412b9855a7dfb2831"
