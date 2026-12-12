//go:build !windows

package terminal_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal"
)

type metadataTree struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Index  int    `json:"idx"`
	Panes  []struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	} `json:"panes"`
}

// Real native PTYs, immutable original pane and public synthetic metadata.
// This verifies actual Main/list-tree/dump-state paths, not Windows display.
func TestNativeMetadataPreservesTreeBindingsAndOriginalInputUnderOutput(t *testing.T) {
	binary := os.Getenv("ASD_METADATA_PRODUCER_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault metadata runtime required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	config := filepath.Join(t.TempDir(), "public.conf")
	prefix := "\""
	if os.Getenv("ASD_METADATA_PREFIX_BASELINE") == "plain" {
		prefix = "C-b"
	}
	literal := "PUBLIC_META_LITERAL_界🙂 " + strings.Repeat("long quoted body ", 64) + "#()"
	if e := os.WriteFile(config, []byte("set -g prefix '"+prefix+"'\nbind-key -T public-meta C-x display-message -p '"+literal+"'\n"), 0600); e != nil {
		t.Fatal(e)
	}
	f := ownedWriterFixtureEnv(t, []string{"PSMUX_CONFIG_FILE=" + config})
	endpointShellMarker(t, f, `ASD_META_PID=$$; ASD_META_COUNT=0; stty -echo; printf '\033[2J\033[HMETA_READY\n'`, "META_READY")
	f.command("set-option", "-g", "-t", f.options.Session, "default-shell", "/bin/sh")
	f.command("split-window", "-h", "-d", "-t", f.options.Session)
	background := 0
	for _, text := range strings.Fields(string(f.command("list-panes", "-t", f.options.Session, "-F", "#{pane_id}"))) {
		id, e := strconv.Atoi(strings.TrimPrefix(text, "%"))
		if e != nil {
			t.Fatal("private pane identity missing")
		}
		if id != f.options.Pane {
			background = id
		}
	}
	if background == 0 {
		t.Fatal("private sibling missing")
	}
	peer, first := viewportClient(t, f)
	query := func(command string) []byte {
		t.Helper()
		value, e := typedPreviewQuery(f, command)
		if e != nil {
			t.Fatal("metadata request failed", e)
		}
		return value
	}
	tree := func() []metadataTree {
		t.Helper()
		var value []metadataTree
		if e := json.Unmarshal(query("list-tree"), &value); e != nil || len(value) != 1 || len(value[0].Panes) != 2 {
			t.Fatal("metadata tree incomplete; body omitted")
		}
		seen := false
		for _, p := range value[0].Panes {
			if p.ID == f.options.Pane {
				seen = true
			}
		}
		if !seen {
			t.Fatal("original metadata identity missing")
		}
		return value
	}
	state := func() json.RawMessage {
		t.Helper()
		var value struct {
			Tree     []metadataTree `json:"tree"`
			Prefix   string         `json:"prefix"`
			Prefix2  string         `json:"prefix2"`
			Bindings []struct {
				Table   string `json:"t"`
				Key     string `json:"k"`
				Command string `json:"c"`
				Repeat  bool   `json:"r"`
			} `json:"bindings"`
			Layout json.RawMessage `json:"layout"`
		}
		body := query("dump-state")
		if e := json.Unmarshal(body, &value); e != nil {
			var syntax *json.SyntaxError
			if errors.As(e, &syntax) {
				t.Fatalf("state metadata invalid JSON at byte %d of %d; body omitted", syntax.Offset, len(body))
			}
			t.Fatalf("state metadata decode failed (%T); body omitted", e)
		}
		if !reflect.DeepEqual(value.Tree, tree()) {
			t.Fatal("state and auxiliary metadata disagree; body omitted")
		}
		if value.Prefix != prefix || value.Prefix2 != "" {
			t.Fatal("native prefix string changed; body omitted")
		}

		found := false
		for _, binding := range value.Bindings {
			if binding.Table == "public-meta" && binding.Key == "C-x" && strings.Contains(binding.Command, literal) {
				found = true
			}
		}
		if !found {
			t.Fatal("original literal binding/quotes missing; body omitted")
		}
		return value.Layout
	}
	tree()
	state()
	target := f.options.Session + ":.%" + strconv.Itoa(background)
	f.command("send-keys", "-t", target, "-l", `stty -echo; i=0; while [ "$i" -lt 100 ]; do j=0; while [ "$j" -lt 100 ]; do printf 'META_BG_%0190d\n' "$j"; j=$((j+1)); done; i=$((i+1)); sleep 0.01; done`)
	f.command("send-keys", "-t", target, "Enter")
	until := time.Now().Add(2 * time.Second)
	for !fastViewText(state(), background, "META_BG_") {
		if time.Now().After(until) {
			t.Fatal("actual private background stdout absent")
		}
		time.Sleep(time.Millisecond)
	}
	var maxInput, maxState, maxControl time.Duration
	for range 20 {
		at := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		in, e := peer.SubmitText(ctx, "test \"$$\" = \"$ASD_META_PID\" && ASD_META_COUNT=$((ASD_META_COUNT+1)); printf '\\033[HMETA_INPUT_%s\\n' \"$ASD_META_COUNT\"\r")
		cancel()
		maxInput = max(maxInput, time.Since(at))
		if e != nil || in.State != terminal.InputWritten {
			t.Fatal("metadata blocked original input", e)
		}
		at = time.Now()
		state()
		maxState = max(maxState, time.Since(at))
		if maxState > 250*time.Millisecond {
			t.Fatal("metadata exceeded local fairness probe bound")
		}
		at = time.Now()
		control := strings.TrimSpace(string(f.command("display-message", "-p", "-t", f.options.Session, "PUBLIC_META_CONTROL")))
		maxControl = max(maxControl, time.Since(at))
		if control != "PUBLIC_META_CONTROL" || maxControl > 250*time.Millisecond {
			t.Fatal("metadata blocked independent control")
		}
	}
	waitPublicMarker(t, f, "META_INPUT_20")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	final, e := peer.Checkpoint(ctx)
	if e != nil {
		t.Fatal("original checkpoint unavailable", e)
	}
	defer final.Release()
	if final.Header().Scope != first.Header().Scope {
		t.Fatal("metadata replaced original pane/Run")
	}
	ackInputClient(t, peer, final)
	t.Logf("panes=2 outer_window=120x32 configured_literal_bytes=%d background_max_lines=10000 output_bytes_per_line=199 background_stdout_observed=true inputs=20 full_states=20 auxiliary_trees=20 controls=20 max_input_us=%d max_state_plus_tree_us=%d max_control_us=%d original_count=20 same_scope=true", len(literal), maxInput.Microseconds(), maxState.Microseconds(), maxControl.Microseconds())
}
