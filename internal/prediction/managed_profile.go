package prediction

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ManagedACP configures one explicitly selected ACP adapter with an isolated
// adapter home and a provider-specific child environment.
func ManagedACP(kind, path, home string) (ACP, error) {
	if !filepath.IsAbs(path) || !filepath.IsAbs(home) {
		return ACP{}, errors.New("适配器和配置目录须为绝对路径")
	}
	info, err := os.Stat(home)
	if err != nil || !info.IsDir() {
		return ACP{}, errors.New("ACP 配置目录不存在或不可访问")
	}
	p := ACP{Executable: path, managed: true}
	switch kind {
	case "codex":
		p.CodexHome = home
	case "claude":
		p.ClaudeHome = home
	default:
		return ACP{}, errors.New("ACP kind 须为 codex 或 claude")
	}
	return p, nil
}

func managedACPEnvironment(environ []string, claude bool) []string {
	var result []string
	for _, entry := range environ {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "PATH", "HOME", "USER", "LOGNAME", "SHELL", "LANG", "LC_ALL", "LC_CTYPE", "TERM", "TMPDIR",
			"SSL_CERT_FILE", "SSL_CERT_DIR", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy":
			result = append(result, entry)
		case "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL", "ANTHROPIC_MODEL":
			if claude {
				result = append(result, entry)
			}
		case "OPENAI_API_KEY", "OPENAI_BASE_URL":
			if !claude {
				result = append(result, entry)
			}
		}
	}
	return result
}
