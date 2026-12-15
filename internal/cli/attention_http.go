package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"
	"github.com/liuhui-code/agent-session-desk/internal/attentionhttp"
	"github.com/liuhui-code/agent-session-desk/internal/backend"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

// An absent file leaves the opt-in adapter disabled. No credentials are created
// or delegated automatically, and HTTP can never choose a product Run.
func prepareHTTPAttention(ctx context.Context, opts backend.Options, stateDir, metadata string) (func(func(tea.Msg)) func(), error) {
	path := filepath.Join(filepath.Dir(metadata), "attention-http.json")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read HTTP attention configuration")
	}
	defer f.Close()
	cfg, err := attentionhttp.Load(f)
	if err != nil {
		return nil, err
	}
	if len(cfg.Bindings) == 0 || len(cfg.Bindings) > 128 {
		return nil, fmt.Errorf("HTTP attention requires 1..128 explicit bindings")
	}
	bindings := make([]attentionhttp.Binding, 0, len(cfg.Bindings))
	for _, b := range cfg.Bindings {
		credentialPath := b.CredentialFile
		if !filepath.IsAbs(credentialPath) {
			credentialPath = filepath.Join(filepath.Dir(path), credentialPath)
		}
		c, e := loadAgentCredential(credentialPath)
		if e != nil {
			return nil, fmt.Errorf("HTTP attention credential unavailable or invalid")
		}
		bindings = append(bindings, attentionhttp.Binding{AgentSession: b.AgentSession, Credential: c})
	}
	db, err := openMetadata(ctx, opts, stateDir)
	if err != nil {
		return nil, err
	}
	listener, err := attentionhttp.New(cfg, bindings, db, nil)
	if err != nil {
		db.Close()
		return nil, err
	}
	return func(send func(tea.Msg)) func() {
		workerCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			defer db.Close()
			listener.Run(workerCtx, func(healthy bool) { send(ui.AttentionHTTPHealth{Healthy: healthy}) })
		}()
		return func() { cancel(); <-done }
	}, nil
}
