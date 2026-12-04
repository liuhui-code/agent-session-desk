package wirev2

import "testing"

func TestModePreparationRejectionIsKnownUnwrittenAndStrict(t *testing.T) {
	body := []byte(`{"schema":1,"type":"input_rejected","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","queued_items":0,"reason":"mode-stale"}`)
	r, e := DecodeInputReceipt(body)
	if e != nil || r.Kind != "input_rejected" || r.Reason != "mode-stale" || r.QueuedItems != 0 {
		t.Fatal("mode observation refusal lost", e)
	}
}
