package wirev2_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestViewRustIndependentSchemaProducer(t *testing.T) {
	path := os.Getenv("ASD_V2_VIEW_BINARY")
	if path == "" {
		t.Skip("set ASD_V2_VIEW_BINARY to isolated Rust view_probe")
	}
	for _, mode := range []string{"--dense", "--unicode", "--delta", "--bad-binding"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, path, mode)
			var output, diagnostic bytes.Buffer
			cmd.Stdout = &output
			cmd.Stderr = &diagnostic
			if e := cmd.Run(); e != nil || ctx.Err() != nil || diagnostic.Len() != 0 {
				t.Fatal("synthetic producer failed", e)
			}
			wireBytes := output.Len()
			b := new(wirev2.ViewBudget)
			d := wirev2.NewViewDecoder(viewScope(), b)
			defer d.Close()
			fixed := b.Used()
			seenView, seenControl := false, false
			for {
				m, v, e := d.Next(&output)
				if mode == "--bad-binding" {
					if e == nil || v != nil || b.Used() != fixed {
						t.Fatal("foreign binding admitted")
					}
					break
				}
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				if v == nil {
					if m.Kind != wirev2.Control || string(m.Data) != `{"type":"pong"}` || seenControl {
						t.Fatal("unexpected control")
					}
					seenControl = true
					continue
				}
				if seenView || m.Kind != wirev2.View || m.ID != 1 || m.Data != nil {
					t.Fatal("unexpected view")
				}
				seenView = true
				if mode == "--dense" {
					if len(v.Rows()) != 200 || len(v.Rows()[199].Runs) != 160 || v.Rows()[199].Runs[159].Text != "x" || !seenControl {
						t.Fatal("dense or control ordering changed")
					}
				} else {
					r := v.Rows()[0].Runs[0]
					if r.Text != "界🙂é" || r.Width != 5 || r.Foreground != 1<<24|255 || r.Background != 2<<24|0x010203 || r.Link != "file:///C:/owned/a.md" {
						t.Fatal("independent schema semantics differ")
					}
					if mode == "--delta" && (!v.Header().Delta || v.Header().BaseSeq != 1 || v.Rows()[0].Index != 1) {
						t.Fatal("delta identity changed")
					}
				}
				t.Logf("mode=%s wire-bytes=%d retained-capacity=%d", mode, wireBytes, b.Used())
				v.Release()
			}
			if mode != "--bad-binding" && (!seenView || !seenControl || b.Used() != fixed) {
				t.Fatal("incomplete fixture or retained owner")
			}
			d.Close()
			if b.Used() != 0 {
				t.Fatal("closed Rust fixture retained decoder quota")
			}
		})
	}
}
