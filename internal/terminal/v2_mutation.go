package terminal

import "github.com/liuhui-code/agent-session-desk/internal/terminal/wirev2"

// CommandState is evidence about an ordered state operation, never a native
// input byte receipt, Agent acceptance or host presentation.
type CommandState uint8

const (
	CommandNotSent CommandState = iota
	CommandApplied
	CommandRejected
	CommandUncertain
)

type v2Mutation uint8

const (
	v2NoMutation v2Mutation = iota
	v2ViewportMutation
	v2CopyMutation
)

type v2InputSpec struct {
	operation, text  string
	cols, rows       uint16
	copyCommand      wirev2.CopyCommand
	copyPointerOwner bool
}
