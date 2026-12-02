// Package ui provides Tab workspaces and management views. Terminal input is
// forwarded only while the selected native terminal owns focus.
package ui

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/charmbracelet/colorprofile"
	"github.com/liuhui-code/agent-session-desk/internal/config"
	"github.com/liuhui-code/agent-session-desk/internal/session"
)

// Service is the narrow boundary between the migrated UI and the session core.
// Implementations must honor cancellation and bound captured output. Attach
// prepares a foreground client; it must not start it or bind its standard I/O.
type Service interface {
	History(context.Context, int) ([]session.HistoryRecord, error)
	List(context.Context) ([]session.Session, error)
	Preview(context.Context, session.Session, int) (session.Preview, error)
	Attach(context.Context, session.Session) (*exec.Cmd, error)
}

type sessionsMsg struct {
	lastTabNumber uint64
	observedAt    time.Time
	attention     []session.AttentionItem
	orderStamps   map[string]string
	generation    uint64
	sessions      []session.Session
	groups        []session.Group
	err           error
}

type previewMsg struct {
	generation uint64
	sessionID  string
	runID      string
	preview    session.Preview
	err        error
}

type attachReadyMsg struct {
	cmd *exec.Cmd
	err error
}

type attachDoneMsg struct{ err error }

// Model implements the stable Bubble Tea v2 API. Mutable UI state is touched
// only by Init/Update; asynchronous commands return values, never mutate it.
type Model struct {
	lastTabNumber                    uint64
	loadDefaultLaunch                func(context.Context) (session.Launch, error)
	readClipboard                    func(context.Context) (string, error)
	presentation                     workspacePresentation
	snippets                         snippetState
	launchSeed                       *session.Launch
	recoveryUI                       recoveryUIState
	diagnostic                       diagnosticState
	project                          projectState
	releaseUI                        releaseState
	openDocument                     func(context.Context, string) error
	attentionObserver                func(session.AttentionSnapshot)
	attentionFocus                   func() bool
	attention                        attentionState
	colorProfile                     colorprofile.Profile
	systemTheme                      systemThemeState
	sessionStop, sessionStopIntent   *sessionStopDialog
	orderStamps                      map[string]string
	sessionOrder                     *sessionOrderMutation
	sessionOrderFailed               bool
	groupRemoval, groupRemovalIntent *groupRemovalDialog
	groupOrder                       *groupOrderMutation
	groupOrderFailed                 bool
	groupDialog                      *groupDialog
	groupIntent                      *groupDialog
	loadQuickLaunch                  func(context.Context) (session.Launch, error)
	rememberLaunch                   func(context.Context, session.Launch) error
	quickCreate                      *quickLaunchState
	quickUncertain                   bool
	launchGroup                      session.Group
	groups                           []session.Group
	groupsObserved                   uint64
	selectedGroupID                  string
	collapsedGroups                  map[string]bool
	preferences                      uiPreferenceState
	saveUISettings                   func(context.Context, config.UISettings) error
	sidebarMode                      string
	sidebarCollapsed                 bool
	rename                           *sessionRename
	renameTarget                     *sessionRename
	search                           *sessionSearch
	clipboard                        hostClipboardState
	sidebarDensity                   string
	saveSidebarDensity               func(context.Context, string) error
	sidebarPreferenceError           error
	densitySettings                  *densitySettings
	launch                           *launchDialog
	ctx                              context.Context
	cancel                           context.CancelFunc
	service                          Service
	styles                           styles
	tokens                           designTokens
	history                          historyState
	activity                         activityState
	workspace                        *workspaceState

	width, height      int
	sessions           []session.Session
	cursor, viewOffset int
	listBusy           bool
	listGeneration     uint64
	listCancel         context.CancelFunc
	listErr            error
	help               bool
	helpPage           helpPage
	attaching          bool
	closed             bool
	status             string

	preview           string
	previewTruncated  bool
	previewErr        error
	previewBusy       bool
	previewGeneration uint64
	previewCancel     context.CancelFunc
	pollGeneration    uint64
	pollPending       bool

	sessionDeletion, sessionDeletionIntent *sessionDeletionDialog
}

func New(ctx context.Context, service Service) *Model {
	return newModelWithTokens(ctx, service, defaultDesignTokens())
}

func newModelWithTokens(ctx context.Context, service Service, tokens designTokens) *Model {
	ctx, cancel := context.WithCancel(ctx)
	m := &Model{ctx: ctx, cancel: cancel, service: service, tokens: tokens, styles: newStyles(tokens, colorprofile.Unknown)}
	m.sidebarDensity = "compact"
	m.sidebarMode = "grouped"
	m.preferences.saved = config.UISettings{SidebarDensity: "compact", SidebarMode: "grouped"}
	m.preferences.wanted = m.preferences.saved
	m.preferences.accepted = m.preferences.saved
	if service, ok := service.(workspaceService); ok {
		capability, explicit := service.(interface{ SupportsTerminal() bool })
		if !explicit || capability.SupportsTerminal() {
			m.workspace = &workspaceState{service: service, focused: true}
		}
	}
	return m
}

// Close releases pending reads. Call it after Program.Run even if the program
// exits because of an external error or signal. It does not stop a session.
func (m *Model) Close() {
	m.presentation = workspacePresentation{}
	m.closed = true
	if d := m.snippets.dialog; d != nil && d.cancel != nil {
		d.cancel()
	}
	m.snippets.dialog = nil
	if d := m.recoveryUI.center; d != nil && d.cancel != nil {
		d.cancel()
	}
	m.recoveryUI.center = nil
	m.attention.center, m.attention.centerIntent = nil, nil
	if m.workspace != nil {
		m.workspace.closeViews()
	}
	m.launchSeed = nil
	m.launch = nil
	m.groupDialog, m.groupIntent = nil, nil
	m.groupOrder = nil
	m.sessionOrder = nil
	if m.groupRemoval != nil && m.groupRemoval.cancel != nil {
		m.groupRemoval.cancel()
	}
	m.groupRemoval, m.groupRemovalIntent = nil, nil
	m.sessionStop, m.sessionStopIntent = nil, nil
	m.sessionDeletion, m.sessionDeletionIntent = nil, nil
	m.search = nil
	m.rename = nil
	m.renameTarget = nil
	m.densitySettings = nil
	m.cancelHistory()
	m.cancel()
	if m.previewCancel != nil {
		m.previewCancel()
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.loadSessions(), m.schedulePoll(), m.syncSystemTheme())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	stamp, track := m.beginPresentation(msg)
	defer m.endPresentation(stamp, track)
	if m.closed {
		return m, nil
	}
	m.observeDiagnostics(msg)
	if cmd, handled := m.releaseEvent(msg); handled {
		return m, cmd
	}
	if cmd, handled := m.recoveryEvent(msg); handled {
		return m, cmd
	}
	if cmd, handled := m.diagnosticEvent(msg); handled {
		return m, cmd
	}
	if cmd, handled := m.companionEvent(msg); handled {
		return m, cmd
	}
	if cmd, handled := m.passiveEvent(msg); handled {
		return m, cmd
	}
	if m.workspace != nil {
		if cmd, handled := m.workspaceModelEvent(msg); handled {
			return m, cmd
		}
	}
	if cmd, ok := m.activityEvent(msg); ok {
		return m, cmd
	}
	switch msg := msg.(type) {
	case historyMsg:
		return m, m.historyResult(msg)
	case tea.WindowSizeMsg:
		var split tea.Cmd
		if m.workspace != nil {
			split = m.finishWorkspaceSplit()
		}
		m.width, m.height = max(0, msg.Width), max(0, msg.Height)
		if m.workspace != nil {
			m.workspace.split.dragging = false
			m.workspace.listClick = workspaceListClick{}
			return m, tea.Batch(split, m.workspaceSize())
		}
		if !m.previewVisible() {
			m.invalidatePreview()
		}
		return m, m.loadPreview()
	case sessionsMsg:
		m.listBusy = false
		if m.listCancel != nil {
			m.listCancel()
			m.listCancel = nil
		}
		if msg.generation != m.listGeneration || m.attaching {
			return m, m.loadSessions()
		}
		m.listErr = msg.err
		if msg.err != nil {
			m.publishAttention()
			m.invalidatePreview()
			return m, nil
		}
		m.groupOrderFailed = false
		m.sessionOrderFailed = false
		selected, hadSelection := m.selected()
		m.lastTabNumber = max(m.lastTabNumber, msg.lastTabNumber)
		m.attention.observedAt = msg.observedAt
		m.sessions = msg.sessions
		m.attention.forms.Reconcile(m.sessions)
		m.acceptAttentionSnapshot(msg.attention)
		m.publishAttention()
		m.groups = msg.groups
		m.orderStamps = msg.orderStamps
		m.groupsObserved++
		m.syncSessionSearch(true)
		m.cursor = min(m.cursor, max(0, len(m.sessions)-1))
		for i, s := range m.sessions {
			if hadSelection && sameRun(s, selected) {
				m.cursor = i
				break
			}
		}
		m.reconcileSidebarSelection(selected, hadSelection)
		next, hasSelection := m.selected()
		if hadSelection != hasSelection || (hasSelection && !sameRun(selected, next)) {
			m.invalidatePreview()
		}
		if m.workspace != nil {
			if len(m.workspace.tabs) == 0 && len(m.sessions) == 0 {
				m.workspace.focused = false
			}
			return m, m.workspaceSessions()
		}
		return m, m.loadPreview()
	case previewMsg:
		// There is at most one outstanding capture. A cancelled capture is
		// allowed to finish before another starts, even when selection changes.
		m.previewBusy = false
		if m.previewCancel != nil {
			m.previewCancel()
			m.previewCancel = nil
		}
		selected, ok := m.selected()
		if msg.generation != m.previewGeneration || !ok ||
			selected.ID != msg.sessionID || selected.RunID != msg.runID ||
			m.attaching || !m.previewVisible() {
			return m, m.loadPreview()
		}
		m.previewErr = msg.err
		if msg.err == nil {
			var truncated bool
			m.preview, truncated = boundedPreview(msg.preview.Text)
			m.previewTruncated = msg.preview.Truncated || truncated
		} else {
			m.preview = ""
			m.previewTruncated = false
		}
	case pollMsg:
		if msg.generation != m.pollGeneration {
			return m, nil
		}
		m.pollPending = false
		return m, m.pollWorkspace()
	case attachReadyMsg:
		if msg.err != nil || msg.cmd == nil {
			if msg.err == nil {
				msg.err = fmt.Errorf("Backend did not return an attach command")
			}
			return m, m.attachFinished(msg.err)
		}
		return m, tea.ExecProcess(msg.cmd, func(err error) tea.Msg { return attachDoneMsg{err} })
	case attachDoneMsg:
		return m, m.attachFinished(msg.err)
	case tea.KeyPressMsg:
		if m.attaching {
			return m, nil
		}
		if m.history.open && msg.String() != "q" && msg.String() != "ctrl+c" {
			return m, m.historyKey(msg.String())
		}
		switch msg.String() {
		case "q", "ctrl+c":
			m.Close()
			return m, tea.Quit
		case "h":
			return m, m.openHistory()
		case "?", "n":
			m.help = !m.help
			if m.help {
				m.invalidatePreview()
			}
			if m.workspace != nil && !m.help {
				return m, m.connectWorkspace()
			}
			return m, m.loadPreview()
		case "esc":
			m.help = false
			if m.workspace != nil {
				return m, m.connectWorkspace()
			}
			return m, m.loadPreview()
		case "r":
			m.status = ""
			return m, tea.Batch(m.loadSessions(), m.loadPreview())
		case "up", "k":
			return m, m.move(-1)
		case "down", "j":
			return m, m.move(1)
		case "home", "g":
			return m, m.move(-len(m.sessions))
		case "end", "G":
			return m, m.move(len(m.sessions))
		case "enter":
			if m.help {
				return m, nil
			}
			return m, m.attach()
		}
	}
	return m, nil
}

func sameRun(a, b session.Session) bool { return a.ID == b.ID && a.RunID == b.RunID }

func (m *Model) selected() (session.Session, bool) {
	if m.cursor < 0 || m.cursor >= len(m.sessions) {
		return session.Session{}, false
	}
	return m.sessions[m.cursor], true
}

func (m *Model) move(delta int) tea.Cmd {
	if m.help {
		return nil
	}
	if m.groupedSidebar() {
		return m.moveGroupedSidebar(delta)
	}
	if len(m.sessions) == 0 {
		return nil
	}
	previous := m.cursor
	m.cursor = min(max(0, m.cursor+delta), len(m.sessions)-1)
	if previous == m.cursor {
		return nil
	}
	m.invalidatePreview()
	return m.loadPreview()
}

func (m *Model) invalidatePreview() {
	m.previewGeneration++
	if m.previewCancel != nil {
		m.previewCancel()
	}
	m.preview, m.previewErr, m.previewTruncated = "", nil, false
}

func (m *Model) loadSessions() tea.Cmd {
	if m.listBusy || m.attaching || m.closed {
		return nil
	}
	m.diagnostic.discoveryStart = time.Now()
	m.listBusy = true
	ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
	m.listCancel = cancel
	generation := m.listGeneration
	return func() tea.Msg {
		defer cancel()
		if service, ok := m.service.(groupService); ok {
			view, err := service.Workspace(ctx)
			return sessionsMsg{observedAt: time.Now(), generation: generation, lastTabNumber: view.LastTabNumber, attention: view.Attention, sessions: view.Sessions, groups: view.Groups, orderStamps: view.OrderStamps, err: err}
		}
		sessions, err := m.service.List(ctx)
		return sessionsMsg{observedAt: time.Now(), generation: generation, sessions: sessions, err: err}
	}
}

func (m *Model) previewVisible() bool {
	if m.history.open || m.help || m.width < m.tokens.layout.singleBelow || m.height < m.tokens.layout.minPreviewHeight {
		return false
	}
	if m.width < m.tokens.layout.stackedBelow {
		contentHeight := m.height - m.tokens.chromeRows()
		listHeight := max(m.tokens.layout.stackedListMin, contentHeight/m.tokens.layout.stackedFraction)
		return contentHeight-listHeight-m.tokens.layout.stackedGap >= m.tokens.layout.previewMin // title, caption and one text row
	}
	return true
}

func (m *Model) schedulePoll() tea.Cmd {
	if m.pollPending || m.attaching || m.closed {
		return nil
	}
	m.pollPending = true
	generation := m.pollGeneration
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return pollMsg{generation} })
}

func (m *Model) attach() tea.Cmd {
	s, ok := m.selected()
	if !ok {
		return nil
	}
	if s.TerminalState != session.TerminalAvailable {
		m.status = "Target terminal unavailable; r Retry"
		return nil
	}
	m.attaching = true
	m.publishAttention()
	m.invalidatePreview()
	m.listGeneration++
	if m.listCancel != nil {
		m.listCancel()
	}
	m.pollGeneration++
	m.pollPending = false
	m.status = "Connecting; use English input. Ctrl+b then d to return"
	ctx := m.ctx
	return func() tea.Msg {
		cmd, err := m.service.Attach(ctx, s)
		return attachReadyMsg{cmd, err}
	}
}

func (m *Model) attachFinished(err error) tea.Cmd {
	m.attaching = false
	if err != nil {
		m.status = "Connection ended: " + label(err.Error())
	} else {
		m.status = "Returned to manager"
	}
	return tea.Batch(m.loadSessions(), m.loadPreview(), m.schedulePoll())
}
