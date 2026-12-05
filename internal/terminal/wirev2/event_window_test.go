package wirev2_test

import (
	"bytes"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"strings"
	"sync"
	"testing"
	"unsafe"
)

func TestEventWindowPaysRawAndTypedOwnersWithinOriginalFullBudget(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = d.ReserveEventWindow(); e != nil {
		t.Fatal(e)
	}
	paid := b.Used()
	if e = d.ReserveEventWindow(); e != nil || b.Used() != paid {
		t.Fatal("window allocated twice")
	}
	pressure := b.Reserve(uint64(wirev2.MaxJSONBudget) - b.Used() - uint64(unsafe.Sizeof(wirev2.ViewLease{})))
	if pressure == nil || b.Used() != wirev2.MaxJSONBudget {
		t.Fatal("ordinary budget not full")
	}
	var frames bytes.Buffer
	appendViewRecords(t, &frames, wirev2.Event, 1, clipboardFixture(bytes.Repeat([]byte("x"), wirev2.MaxClipboardText)))
	owner, e := d.NextOutput(&frames, true)
	if e != nil {
		t.Fatal("raw event not prepaid", e)
	}
	value, e := owner.Clipboard(clipboardScope())
	if e != nil {
		t.Fatal("typed event not prepaid", e)
	}
	if len(value.Text()) != wirev2.MaxClipboardText || b.Used() != wirev2.MaxJSONBudget {
		t.Fatal("event raised original budget or lost text")
	}
	owner.Release()
	pressure.Release()
	d.Close()
	if b.Used() == 0 {
		t.Fatal("live event returned parent reservation early")
	}
	value.Release()
	d.Close()
	if b.Used() != 0 {
		t.Fatal("parent reservation retained after final owner", b.Used())
	}
}

func TestEventWindowFitsBoundedQueueAndOneMaximumAdmissionProbe(t *testing.T) {
	b := new(wirev2.ViewBudget)
	plain := new(wirev2.Decoder)
	d, e := plain.Owned(b)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	if e = d.ReserveEventWindow(); e != nil {
		t.Fatal(e)
	}
	var frames bytes.Buffer
	var total int
	for i := 1; i <= 65; i++ {
		size := 2800
		if i == 65 {
			size = wirev2.MaxClipboardText
		}
		fixture := func(n int) []byte {
			data := clipboardFixture(bytes.Repeat([]byte("x"), n))
			return []byte(strings.ReplaceAll(strings.ReplaceAll(string(data), `"event_id":9`, fmt.Sprintf(`"event_id":%d`, i+100)), `"delivery_seq":1`, fmt.Sprintf(`"delivery_seq":%d`, i)))
		}
		data := fixture(size)
		if i <= 64 {
			for {
				next := fixture(size + 1)
				if len(next) > 4096 {
					break
				}
				size++
				data = next
			}
		}
		if i <= 64 {
			total += len(data)
		}
		appendViewRecords(t, &frames, wirev2.Event, uint64(i), data)
	}
	if total > wirev2.MaxPendingEventBytes || total < wirev2.MaxPendingEventBytes-256 {
		t.Fatal("queue fixture exceeded protocol bound")
	}
	var events []*wirev2.ClipboardEvent
	for range 65 {
		owner, e := d.NextOutput(&frames, true)
		if e != nil {
			t.Fatal(e)
		}
		event, e := owner.Clipboard(clipboardScope())
		owner.Release()
		if e != nil {
			t.Fatal("bound insufficient before queue validation", e)
		}
		events = append(events, event)
	}
	// The 65th is decoded only to let the separate event queue reject it; this
	// wire allocator test grants no queue admission or host permission.
	d.Close()
	for _, event := range events {
		event.Release()
	}
	if b.Used() != 0 {
		t.Fatal("closed queue owners retained reservation", b.Used())
	}
}

func TestEventWindowConcurrentInitializationAndCloseRetireParent(t *testing.T) {
	for range 100 {
		b := new(wirev2.ViewBudget)
		plain := new(wirev2.Decoder)
		d, e := plain.Owned(b)
		if e != nil {
			t.Fatal(e)
		}
		var done sync.WaitGroup
		for range 4 {
			done.Go(func() { _ = d.ReserveEventWindow() })
		}
		done.Go(d.Close)
		done.Wait()
		d.Close()
		if b.Used() != 0 {
			t.Fatal("late initialization revived closed reservation", b.Used())
		}
	}
}
