package backend

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRuntimeContractAndLegacyCompactBundleProfiles(t *testing.T) {
	hashes := TerminalBundleFingerprints()
	if hashes["psmux.exe"] != selectedPSMuxHash || legacyPSMuxHash == compactPSMuxHash {
		t.Fatal("ambiguous runtime contract")
	}
	hashes["psmux.exe"] = "not pinned"
	if TerminalBundleFingerprints()["psmux.exe"] != selectedPSMuxHash {
		t.Fatal("caller changed runtime policy")
	}
	for _, dir := range []string{os.Getenv("ASD_COMPACT_BUNDLE"), os.Getenv("ASD_LEGACY_BUNDLE")} {
		if dir == "" {
			continue
		}
		if !filepath.IsAbs(dir) {
			t.Fatal("explicit absolute test bundle required")
		}
		if err := validateTerminalBundle(dir); err != nil {
			t.Fatal(err)
		}
	}
}
