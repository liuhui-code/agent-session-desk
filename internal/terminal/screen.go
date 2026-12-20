// Package terminal models a bounded terminal screen and an interactive client.
// Terminal character attributes are program output, not application UI styling.
package terminal

// These are defensive transport limits, not accepted resource budgets.
const (
	MaxWidth         = 500
	MaxHeight        = 200
	MaxFrameBytes    = 2 * 1024 * 1024
	MaxLinkBytes     = 4096
	MaxLinksBytes    = 64 * 1024
	MaxFormScanBytes = 16 * 1024
)

type Screen struct {
	Program                     ProgramObservation
	owner                       *screenOwner
	readOnly                    bool
	Width, Height               int
	Cursor                      Cursor
	Rows                        []Row
	AlternateScreen, WantsMouse bool
	CopyMode                    bool
	ScrollbackOffset            uint64
	Status                      string
	CopyPrompt                  *CopyPrompt
	Selection                   *Selection
	CopyCursor                  *Cursor
	CopyHighlights              []CopyHighlight
}

type Selection struct {
	StartRow, StartCol, EndRow, EndCol int
	Mode                               string
}

type CopyHighlight struct{ Row, Start, End, Kind int }

// CopyStyles contains generated character attributes for native copy metadata.
// The application supplies its token-owned styles; source VT is never executed.
type CopyStyles struct {
	Selection  Run
	Highlights [4]Run
}

// CopyPrompt offsets are UTF-8 byte positions reported by the native server,
// not terminal cells. Renderers convert them only after boundary validation.
type CopyPrompt struct {
	Text                    string
	LabelBytes, CursorBytes int
}

type Cursor struct {
	X, Y    int
	Visible bool
	Shape   int
}

// Run is a style run; Width is its total cell width, not one glyph width.
type Run struct {
	packedColors   [3]uint32 // transient typed projection; string overrides take priority
	Text           string    `json:"text"`
	Foreground     string    `json:"fg"`
	Background     string    `json:"bg"`
	Flags          uint8     `json:"flags"`
	Underline      uint8     `json:"ul,omitempty"`
	UnderlineColor string    `json:"ulc,omitempty"`
	Width          int       `json:"width"`
	// nil means no explicit link; an empty target means invalid metadata and
	// must never fall back to interpreting the displayed label as a filename.
	Link *string `json:"link,omitempty"`
}
