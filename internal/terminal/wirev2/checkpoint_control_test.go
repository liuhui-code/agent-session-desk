package wirev2_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
)

func TestControlPhaseRejectsViewBeforeBodyAndLargeAllocation(t *testing.T) {
	data := make([]byte, wirev2.MaxRecord)
	binary.BigEndian.PutUint32(data[:4], wirev2.MaxRecord)
	data[4], data[5] = 2, byte(wirev2.View)
	binary.BigEndian.PutUint16(data[6:8], wirev2.First)
	binary.BigEndian.PutUint64(data[8:16], 1)
	binary.BigEndian.PutUint32(data[20:24], wirev2.MaxView)
	r := bytes.NewReader(data)
	d := new(wirev2.Decoder)
	if _, e := d.NextControl(r); e == nil {
		t.Fatal("pre-binding view was admitted")
	}
	remaining := r.Len()
	if remaining != len(data)-wirev2.HeaderBytes {
		t.Fatal("refused kind consumed its body")
	}
	if _, e := d.NextControl(r); e == nil || r.Len() != remaining {
		t.Fatal("failed decoder resumed or read more bytes")
	}
	measurement := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			r := bytes.NewReader(data)
			d := new(wirev2.Decoder)
			_, _ = d.NextControl(r)
		}
	})
	if measurement.AllocedBytesPerOp() >= wirev2.MaxControl {
		t.Fatal("refused kind allocated a payload-sized buffer")
	}
	t.Logf("header-only refusal retained history; alloced_bytes_per_operation=%d", measurement.AllocedBytesPerOp())
}
func TestCheckpointControlStrictSchemaAndSafeFailureLabels(t *testing.T) {
	key := [16]byte{1}
	ack, e := wirev2.EncodeViewAcknowledgement(2, key, 1, 1)
	if e != nil || !bytes.Contains(ack, []byte(`"type":"view_ack"`)) {
		t.Fatal("canonical ack not encoded")
	}
	request, e := wirev2.EncodeCheckpointRequest(3, key)
	if e != nil || !bytes.Contains(request, []byte(`"type":"checkpoint"`)) {
		t.Fatal("canonical checkpoint not encoded")
	}
	valid := []byte(`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":2,"binding":"01000000000000000000000000000000"}`)
	if result, e := wirev2.DecodeCheckpointResult(valid); e != nil || result.RequestID != 3 || result.Seq != 2 {
		t.Fatal("valid result rejected")
	}
	for _, bad := range []string{
		`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":2,"extra":0}`,
		`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":2.0}`,
		`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":null}`,
		`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":2,"seq":3}`,
	} {
		if result, e := wirev2.DecodeCheckpointResult([]byte(bad)); e == nil || result != (wirev2.CheckpointResult{}) {
			t.Fatal("invalid result returned partial state")
		}
	}
	for _, body := range []string{
		`{"schema":1,"type":"failed","phase":"private-source","reason":"do-not-log","declared":9,"read":4}`,
		`{"schema":1,"type":"failed","phase":"identity","reason":"stale-scope","declared":0,"read":0}`,
		`{"schema":1,"type":"failed","phase":"identity","reason":"stale-scope","declared":0,"read":0,"private-source":"do-not-log"}`,
	} {
		e, ok := wirev2.DecodeEndpointFailure([]byte(body))
		if !ok || e == nil {
			t.Fatal("failure record ignored")
		}
		if bytes.Contains([]byte(fmt.Sprintf("%v %#v %q", e, e, e)), []byte("private-source")) || bytes.Contains([]byte(e.Error()), []byte("do-not-log")) {
			t.Fatal("peer text leaked into safe diagnostic")
		}
	}
}

func TestCheckpointResultRequiresBindingIdentity(t *testing.T) {
	unscoped := []byte(`{"schema":1,"type":"checkpoint_result","request_id":3,"view_epoch":1,"seq":2}`)
	if _, e := wirev2.DecodeCheckpointResult(unscoped); e == nil {
		t.Fatal("unscoped result accepted")
	}
}

func TestEndpointViewSendDeadlineKeepsSafeSpecificPhase(t *testing.T) {
	body := []byte(`{"schema":1,"type":"failed","phase":"endpoint","reason":"view-send-timeout","declared":0,"read":0}`)
	e, ok := wirev2.DecodeEndpointFailure(body)
	if !ok || e == nil || !bytes.Contains([]byte(e.Error()), []byte("peer-endpoint: view-send-timeout")) {
		t.Fatal("logical view send expiry collapsed into a generic refusal")
	}
}

func TestEventFailuresUseOnlyFixedSafeStageLabels(t *testing.T) {
	for _, reason := range []string{"capacity", "resource-limit", "ack-order", "sequence-exhausted", "scope", "message-limit", "producer-ended", "producer-timeout"} {
		body := []byte(fmt.Sprintf(`{"schema":1,"type":"failed","phase":"event","reason":"%s","declared":0,"read":0}`, reason))
		e, ok := wirev2.DecodeEndpointFailure(body)
		if !ok || e == nil || !bytes.Contains([]byte(e.Error()), []byte("peer-event: "+reason)) {
			t.Fatal("known event failure lost its safe phase")
		}
	}
	body := []byte(`{"schema":1,"type":"failed","phase":"event","reason":"public-untrusted-value","declared":0,"read":0}`)
	e, ok := wirev2.DecodeEndpointFailure(body)
	if !ok || e == nil || bytes.Contains([]byte(e.Error()), []byte("public-untrusted-value")) {
		t.Fatal("untrusted event label escaped local classification")
	}
}

func TestInputUncertainFailureRemainsSpecificWithoutTrustingPeerText(t *testing.T) {
	for _, pair := range [][2]string{{"input", "mode-query-unavailable"}, {"endpoint", "input-mode-timeout"}, {"input", "control-uncertain"}, {"input", "console-uncertain"}, {"input", "handler-uncertain"}, {"input", "native-uncertain"}, {"input", "native-unavailable"}, {"input", "native-fence-missing"}, {"input", "producer-ended"}, {"endpoint", "input-assembly-timeout"}, {"endpoint", "input-queue-timeout"}, {"endpoint", "input-main-timeout"}, {"endpoint", "input-native-timeout"}} {
		body := []byte(fmt.Sprintf(`{"schema":1,"type":"failed","phase":"%s","reason":"%s","declared":0,"read":0}`, pair[0], pair[1]))
		e, ok := wirev2.DecodeEndpointFailure(body)
		if !ok || e == nil || !bytes.Contains([]byte(e.Error()), []byte("peer-input: "+pair[1])) {
			t.Fatal("partial native input evidence collapsed into generic refusal")
		}
	}
	for _, phase := range []string{"input", "other"} {
		body := []byte(fmt.Sprintf(`{"schema":1,"type":"failed","phase":"%s","reason":"do-not-log-input","declared":0,"read":0}`, phase))
		e, ok := wirev2.DecodeEndpointFailure(body)
		if !ok || e == nil || bytes.Contains([]byte(fmt.Sprintf("%v %#v %q", e, e, e)), []byte("do-not-log-input")) {
			t.Fatal("untrusted input label escaped classification")
		}
	}
}
