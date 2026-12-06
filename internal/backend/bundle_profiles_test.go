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

func TestFixedCandidateBundleDoesNotBroadenTheDefaultProfile(t *testing.T) {
	dir := os.Getenv("ASD_V2_FIXED_RUNTIME_DIRECTORY")
	if dir == "" {
		t.Skip("opt-in actual fixed candidate PE/DLL files")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("absolute candidate bundle required")
	}
	matches := verifyBundleFile(filepath.Join(dir, "psmux.exe"), selectedPSMuxHash) == nil
	err := validateTerminalBundle(dir)
	if matches && err != nil {
		t.Fatal("explicit candidate profile refused its exact artifact", err)
	}
	if !matches && err == nil {
		t.Fatal("default/historical profile accepted the new candidate")
	}
}
