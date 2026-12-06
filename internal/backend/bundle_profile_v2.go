//go:build transportv2runtime

package backend

// ADR-0097 acceptance-only fixed artifact, without spies or fault injection.
// This tag selects its updater/runtime identity, not the default v2 transport.
// Source and cross-build evidence are linked from ADR-0097 §6.3/§9.
const selectedPSMuxHash = "bf105f049f28cce146ff755e3289ab3eec01ef89956c99fc47e94071679f162b"
