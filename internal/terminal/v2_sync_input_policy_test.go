package terminal

import (
	"context"
	"errors"
	"testing"
)

func TestViewWaitCannotHideOriginalReleaseObligationOrFailedBinding(t *testing.T) {
	for _, kind := range []string{"unadmitted", "program-hold", "copy-hold", "closed"} {
		t.Run(kind, func(t *testing.T) {
			core := new(PSMuxV2View)
			switch kind {
			case "program-hold":
				core.gestures[0] = new(v2MouseGesture)
			case "copy-hold":
				core.copyGesture = new(v2CopyGesture)
			case "closed":
				core.closed = true
			}
			c := &PSMuxV2Connection{core: core}
			for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
				e := c.inputWaitError(cause)
				if errors.Is(e, ErrInputNotSent) != (kind == "unadmitted") || !errors.Is(e, cause) {
					t.Fatal("wait classification lost cancellation or release obligation", e)
				}
			}
			cause := errors.New("local structural refusal")
			if c.inputWaitError(cause) != cause {
				t.Fatal("non-wait failure reclassified")
			}
		})
	}
}
