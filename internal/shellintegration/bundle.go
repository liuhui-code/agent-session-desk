package shellintegration

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/liuhui-code/agent-session-desk/third_party/psreadline"
)

// Ensure publishes a fixed, offline module once per user cache/version. Existing
// files are verified before use and never repaired or overwritten implicitly.
func Ensure(root string) (string, error) {
	files, err := moduleFiles()
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return "", fmt.Errorf("shell completion cache unavailable")
	}
	parent := root
	for _, part := range []string{"", "AgentSessionDesk", "shell-completion"} {
		if part != "" {
			parent = filepath.Join(parent, part)
		}
		if err = directory(parent); err != nil {
			return "", err
		}
	}
	dest := filepath.Join(parent, "psreadline-2.4.5-"+psreadline.SHA256[:12])
	manifest := filepath.Join(dest, "PSReadLine.psd1")
	if _, err = os.Lstat(dest); err == nil {
		return manifest, verifyModule(dest, files)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("shell completion cache unavailable")
	}
	temp, err := os.MkdirTemp(parent, ".psreadline-")
	if err != nil {
		return "", fmt.Errorf("shell completion cache unavailable")
	}
	defer os.RemoveAll(temp)
	for name, data := range files {
		path := filepath.Join(temp, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return "", fmt.Errorf("shell completion cache unavailable")
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			return "", fmt.Errorf("shell completion cache unavailable")
		}
	}
	if err = verifyModule(temp, files); err != nil {
		return "", err
	}
	if err = os.Rename(temp, dest); err != nil {
		// Another starter may have published the same immutable version meanwhile.
		if err = verifyModule(dest, files); err != nil {
			return "", err
		}
	}
	return manifest, nil
}

func directory(path string) error {
	if err := os.Mkdir(path, 0700); err != nil && !os.IsExist(err) {
		return fmt.Errorf("shell completion cache unavailable")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("shell completion cache must contain ordinary directories")
	}
	return nil
}

func moduleFiles() (map[string][]byte, error) {
	data, err := psreadline.Assets.ReadFile(psreadline.ArchiveName)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != psreadline.SHA256 {
		return nil, fmt.Errorf("packaged shell completion checksum mismatch")
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 32 {
		return nil, fmt.Errorf("packaged shell completion invalid")
	}
	files := make(map[string][]byte, len(z.File))
	total := 0
	for _, f := range z.File {
		name := f.Name
		if f.FileInfo().IsDir() {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(name)) || strings.ContainsAny(name, "\\:") || f.Mode()&os.ModeSymlink != 0 || f.UncompressedSize64 > 2<<20 {
			return nil, fmt.Errorf("packaged shell completion member invalid")
		}
		if _, ok := files[name]; ok {
			return nil, fmt.Errorf("packaged shell completion member duplicated")
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		b, e := io.ReadAll(io.LimitReader(r, 2<<20+1))
		_ = r.Close()
		total += len(b)
		if e != nil || len(b) > 2<<20 || total > 8<<20 {
			return nil, fmt.Errorf("packaged shell completion size invalid")
		}
		files[name] = b
	}
	if len(files["PSReadLine.psd1"]) == 0 || len(files["License.txt"]) == 0 {
		return nil, fmt.Errorf("packaged shell completion manifest missing")
	}
	return files, nil
}

func verifyModule(root string, files map[string][]byte) error {
	st, err := os.Lstat(root)
	if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("shell completion cache changed; module not loaded")
	}
	for name, want := range files {
		path := root
		parts := strings.Split(name, "/")
		for _, part := range parts[:len(parts)-1] {
			path = filepath.Join(path, part)
			st, err := os.Lstat(path)
			if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("shell completion cache changed; module not loaded")
			}
		}
		path = filepath.Join(path, parts[len(parts)-1])
		st, err := os.Lstat(path)
		if err != nil || !st.Mode().IsRegular() || st.Size() != int64(len(want)) {
			return fmt.Errorf("shell completion cache changed; module not loaded")
		}
		got, err := os.ReadFile(path)
		if err != nil || sha256.Sum256(got) != sha256.Sum256(want) {
			return fmt.Errorf("shell completion cache changed; module not loaded")
		}
	}
	return nil
}
