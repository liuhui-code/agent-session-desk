//go:build !compactruntime || transportv2runtime

package backend

import (
	"os"
	"path/filepath"
	"testing"
)

func TestV2RuntimeProfileHasAnIndependentPinnedContract(t *testing.T) {
	if !selectedV2Transport {
		t.Fatal("default and explicit v2 profiles must exercise ordinary v2 entry")
	}
	if len(selectedPSMuxHash) != 64 || selectedPSMuxHash == legacyPSMuxHash || selectedPSMuxHash == compactPSMuxHash {
		t.Fatal("explicit v2 acceptance build still publishes a historical runtime contract")
	}
	if TerminalBundleFingerprints()["psmux.exe"] != selectedPSMuxHash {
		t.Fatal("contract differs from bundle pin")
	}
	if dir := os.Getenv("ASD_V2_FIXED_RUNTIME_DIRECTORY"); dir != "" {
		if !filepath.IsAbs(dir) {
			t.Fatal("absolute isolated candidate bundle required")
		}
		if err := validateTerminalBundle(dir); err != nil {
			t.Fatal(err)
		}
	}
}
