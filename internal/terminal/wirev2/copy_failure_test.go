package wirev2_test

import (
	"errors"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"
	"testing"
)

func TestCopyFailuresKeepStaticStageAndReason(t *testing.T) {
	for _, reason := range []string{"selection-work-limit", "selection-text-limit", "selection-bounds", "selection-stale", "parser-unavailable", "target-missing", "resource-limit", "duplicate-yank", "closed", "nested-operation", "native-copy-failed", "binding-refused", "binding-failed", "interaction-work-limit"} {
		t.Run(reason, func(t *testing.T) {
			e, ok := wirev2.DecodeEndpointFailure([]byte(fmt.Sprintf(`{"schema":1,"type":"failed","phase":"copy","reason":"%s","declared":0,"read":0}`, reason)))
			var failure *wirev2.Error
			if !ok || !errors.As(e, &failure) || failure.Phase != "peer-copy" || failure.Reason != reason {
				t.Fatal("lost structural cause", e)
			}
		})
	}
}
