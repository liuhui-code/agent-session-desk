package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/BurntSushi/toml"
	"github.com/liuhui-code/agent-session-desk/internal/prediction"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"github.com/liuhui-code/agent-session-desk/internal/ui"
)

const acpTerminalCommand = "acp-terminal"

type acpTerminalAgent struct {
	Kind, Adapter, Home string
}

type acpTerminalProfile struct {
	SchemaVersion int `toml:"schema_version"`
	Agent         acpTerminalAgent
	Prediction    struct {
		Kind, Adapter, Home string
		ShareTurnText       bool `toml:"share_turn_text"`
	}
}

func loadACPTerminalProfile(path string) (prediction.ACP, prediction.Provider, error) {
	var main prediction.ACP
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return main, nil, errors.New("ACP 配置须为可读取的普通 TOML 文件")
	}
	file, err := os.Open(path)
	if err != nil {
		return main, nil, err
	}
	defer file.Close()
	info, err = file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return main, nil, errors.New("ACP 配置须为普通 TOML 文件")
	}
	const limit = 16 << 10
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(raw) > limit {
		return main, nil, errors.New("ACP 配置无法读取或超过 16 KiB")
	}
	var p acpTerminalProfile
	meta, err := toml.Decode(string(raw), &p)
	if err != nil || p.SchemaVersion != 1 || len(meta.Undecoded()) != 0 {
		return main, nil, errors.New("ACP TOML 配置无效，须使用 schema_version = 1 与已知字段")
	}
	mainHome, err := canonicalAgentHome(p.Agent.Home)
	if err != nil {
		return main, nil, err
	}
	main, err = prediction.ManagedACP(p.Agent.Kind, p.Agent.Adapter, mainHome)
	if err != nil {
		return main, nil, err
	}
	if !p.Prediction.ShareTurnText {
		return main, nil, nil
	}
	if !filepath.IsAbs(p.Prediction.Home) || !filepath.IsAbs(p.Prediction.Adapter) ||
		(p.Prediction.Kind != "codex" && p.Prediction.Kind != "claude") {
		return main, nil, errors.New("预测配置须包含受支持的 kind、绝对适配器路径及绝对配置目录")
	}
	predictionHome, err := canonicalAgentHome(p.Prediction.Home)
	if err != nil {
		return main, nil, nil
	}
	if overlappingAgentHomes(mainHome, predictionHome) {
		return main, nil, errors.New("ACP 主会话与预测配置目录须独立且互不包含")
	}
	provider, err := prediction.ManagedACP(p.Prediction.Kind, p.Prediction.Adapter, predictionHome)
	if err != nil {
		return main, nil, nil
	}
	return main, provider, nil
}

func canonicalAgentHome(path string) (string, error) {
	if !filepath.IsAbs(path) {
		return "", errors.New("ACP 配置目录须为绝对路径")
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", errors.New("无法确认 ACP 配置目录")
	}
	return path, nil
}

func overlappingAgentHomes(a, b string) bool {
	return agentHomeContains(a, b) || agentHomeContains(b, a)
}

func agentHomeContains(base, candidate string) bool {
	baseInfo, err := os.Stat(base)
	if err != nil {
		return false
	}
	for {
		info, err := os.Stat(candidate)
		if err == nil && os.SameFile(baseInfo, info) {
			return true
		}
		parent := filepath.Dir(candidate)
		if parent == candidate {
			return false
		}
		candidate = parent
	}
}

func acpTerminalLaunch(l session.Launch, path string) (session.Launch, error) {
	if runtime.GOOS != "darwin" {
		return l, errors.New("托管 ACP 会话当前开放给 macOS")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return l, err
	}
	main, _, err := loadACPTerminalProfile(path)
	if err != nil {
		return l, err
	}
	if l.Name == "" {
		l.Name = filepath.Base(main.Executable) + " (ACP)"
	}
	l.Executable, err = os.Executable()
	if err != nil {
		return l, err
	}
	l.Args = []string{acpTerminalCommand, path}
	return l, l.Validate()
}

func runACPTerminal(ctx context.Context, args []string, input io.Reader, output io.Writer) error {
	if runtime.GOOS != "darwin" || len(args) != 1 || !filepath.IsAbs(args[0]) || os.Getenv("TMUX_PANE") == "" {
		return errors.New("请用 asd start --acp-profile FILE 启动托管 ACP 会话")
	}
	main, provider, err := loadACPTerminalProfile(args[0])
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return ui.RunACPTerminal(ctx, input, output, func(ctx context.Context) (ui.ACPConversation, error) {
		client, err := main.OpenConversation(ctx, cwd)
		if err != nil {
			return nil, err
		}
		return client, nil
	}, provider)
}
