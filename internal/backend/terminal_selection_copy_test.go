package backend

import (
	"context"
	"reflect"
	"testing"
)

func TestSelectionCopyBindsOnlyValidatedProductServer(t *testing.T) {
	b := newFake(t)
	s := startFake(t, b)
	before := len(commandLog(t))
	if err := b.prepareSelectionCopy(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	log := commandLog(t)[before:]
	if len(log) != 2 {
		t.Fatal("unexpected configuration commands", log)
	}
	for i, table := range []string{"copy-mode", "copy-mode-vi"} {
		want := []string{"-L", b.namespace, "-f", b.config, "-t", s.BackendID, "bind-key", "-T", table, "C-c", "send-keys", "-X", "copy-selection-no-clear"}
		if !reflect.DeepEqual(log[i], want) {
			t.Fatal("binding escaped exact original server or copy table", log[i])
		}
	}
	t.Setenv("ASD_TEST_BACKEND_FAIL", "bind-key")
	before = len(commandLog(t))
	if err := b.prepareSelectionCopy(context.Background(), s); err == nil {
		t.Fatal("binding refusal granted interaction")
	}
	if len(commandLog(t)) != before+1 {
		t.Fatal("uncertain binding retried")
	}
}
