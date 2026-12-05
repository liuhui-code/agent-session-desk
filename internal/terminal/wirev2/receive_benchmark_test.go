package wirev2_test

import (
	"bytes"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

// Codec-only paired dense ownership probe. Does not measure PTY throughput,
// Model.Update, host rendering, RSS acceptance or Windows physical feedback.
func BenchmarkDenseWireViewPair(b *testing.B) {
	data := denseView()
	var frames bytes.Buffer
	for id := uint64(1); id <= 2; id++ {
		parts, e := wirev2.NewFragments(wirev2.Message{Kind: wirev2.View, ID: id, Data: data})
		if e != nil {
			b.Fatal(e)
		}
		for {
			part, ok := parts.Next()
			if !ok {
				break
			}
			if e = wirev2.WriteRecord(&frames, part); e != nil {
				b.Fatal(e)
			}
		}
	}
	raw := frames.Bytes()
	scope := viewScope()
	b.ReportAllocs()
	b.SetBytes(int64(len(raw)))
	b.ResetTimer()
	for range b.N {
		budget := new(wirev2.ViewBudget)
		decoder := wirev2.NewViewDecoder(scope, budget)
		reader := bytes.NewReader(raw)
		_, first, e := decoder.Next(reader)
		if e != nil {
			b.Fatal(e)
		}
		_, second, e := decoder.Next(reader)
		if e != nil {
			first.Release()
			b.Fatal(e)
		}
		first.Release()
		second.Release()
		if closer, ok := any(decoder).(interface{ Close() }); ok {
			closer.Close()
		}
		if budget.Used() != 0 {
			b.Fatal("codec probe retained owner", budget.Used())
		}
	}
}
