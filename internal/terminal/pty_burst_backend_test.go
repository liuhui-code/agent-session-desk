//go:build !windows

package terminal_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/liuhui-code/agent-session-desk/internal/terminal"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The private Python reader uses raw mode and records only counts/hash.
// It never records an input body or assumes a shell accepted written bytes.
func TestNativeRawBurstPreservesExactBytesAndOriginalScope(t *testing.T) {
	binary := os.Getenv("ASD_POPUP_CAPTURE_BACKEND")
	if binary == "" {
		t.Skip("explicit isolated no-fault native byte reader required")
	}
	t.Setenv("ASD_WRITER_BACKEND", binary)
	f := ownedWriterFixture(t)
	peer, first := viewportClient(t, f)
	root := t.TempDir()
	script := filepath.Join(root, "public.py")
	proof := filepath.Join(root, "public.json")
	body := `import os,sys,tty,termios,select,time,json,hashlib
before=termios.tcgetattr(0);tty.setraw(0);os.write(1,b'\x1b[HRAW_READY\r\n');buf=bytearray();digest=hashlib.sha256();frames=0;size=0;until=time.monotonic()+5
try:
 while time.monotonic()<until:
  if not select.select([0],[],[],.05)[0]:continue
  data=os.read(0,65536)
  if not data:break
  buf.extend(data)
  if len(buf)>65536:raise RuntimeError('bound')
  while b'\r' in buf:
   line,rest=buf.split(b'\r',1);buf=bytearray(rest);line+=b'\r';digest.update(line);size+=len(line)
   if line==b'public-query\r':
    with open(sys.argv[1],'w') as f:json.dump({'frames':frames,'bytes':size,'digest':digest.hexdigest()},f)
    os.write(1,b'\x1b[HRAW_DONE\r\n');sys.exit(0)
   frames+=1
finally:termios.tcsetattr(0,termios.TCSANOW,before)
`
	if e := os.WriteFile(script, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	r, e := peer.SubmitText(ctx, "/usr/bin/python3 "+quote(script)+" "+quote(proof)+"\r")
	if e != nil || r.State != terminal.InputWritten {
		t.Fatal(e)
	}
	waitPublicMarker(t, f, "RAW_READY")
	const command = `test "$$" = "$ASD_POPUP_PID" && ASD_POPUP_COUNT=$((ASD_POPUP_COUNT+1)); printf '\033[HPOPUP_INPUT_%s\n' "$ASD_POPUP_COUNT"` + "\r"
	var expected strings.Builder
	for range 20 {
		r, e := peer.SubmitText(ctx, command)
		if e != nil || r.State != terminal.InputWritten {
			t.Fatal(e)
		}
		expected.WriteString(command)
	}
	r, e = peer.SubmitText(ctx, "public-query\r")
	if e != nil || r.State != terminal.InputWritten {
		t.Fatal(e)
	}
	expected.WriteString("public-query\r")
	waitPublicMarker(t, f, "RAW_DONE")
	data, e := os.ReadFile(proof)
	if e != nil {
		t.Fatal(e)
	}
	var result struct {
		Frames int
		Bytes  int
		Digest string
	}
	if e = json.Unmarshal(data, &result); e != nil {
		t.Fatal(e)
	}
	want := sha256.Sum256([]byte(expected.String()))
	if result.Frames != 20 || result.Bytes != expected.Len() || result.Digest != hex.EncodeToString(want[:]) {
		t.Fatalf("raw input mismatch frames=%d bytes=%d digest_match=%t", result.Frames, result.Bytes, result.Digest == hex.EncodeToString(want[:]))
	}
	view, e := peer.Checkpoint(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer view.Release()
	if view.Header().Scope != first.Header().Scope {
		t.Fatal("raw reader changed original scope")
	}
	ackInputClient(t, peer, view)
	t.Logf("raw_frames=20 raw_bytes=%d exact_sha256=true original_scope=true body_recorded=false", result.Bytes)
}
