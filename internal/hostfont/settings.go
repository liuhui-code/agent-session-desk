// Package hostfont changes only the explicitly managed portable host profile.
// It never sends terminal input or manufactures keyboard/mouse events.
package hostfont

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/liuhui-code/agent-session-desk/internal/session"
	"io"
	"os"
)

const maxSettings = 64 << 10

func read(root *os.Root, name string) ([]byte, error) {
	st, e := root.Lstat(name)
	if e != nil || !st.Mode().IsRegular() || st.Size() > maxSettings {
		return nil, fmt.Errorf("portable font settings unavailable")
	}
	f, e := root.Open(name)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(st, opened) {
		return nil, fmt.Errorf("portable font settings changed")
	}
	b, e := io.ReadAll(io.LimitReader(f, maxSettings+1))
	if len(b) > maxSettings {
		return nil, fmt.Errorf("portable font settings too large")
	}
	return b, e
}
func object(raw json.RawMessage) (map[string]json.RawMessage, error) {
	var doc map[string]json.RawMessage
	if json.Unmarshal(raw, &doc) != nil || doc == nil {
		return nil, fmt.Errorf("portable font settings invalid")
	}
	return doc, nil
}
func encoded(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func resized(raw []byte, profile string, delta int) ([]byte, error) {
	doc, e := object(bytes.TrimPrefix(raw, []byte{0xef, 0xbb, 0xbf}))
	if e != nil {
		return nil, e
	}
	profiles, e := object(doc["profiles"])
	if e != nil {
		return nil, e
	}
	var rows []map[string]json.RawMessage
	if json.Unmarshal(profiles["list"], &rows) != nil {
		return nil, fmt.Errorf("portable profiles invalid")
	}
	var target map[string]json.RawMessage
	for _, row := range rows {
		var id string
		json.Unmarshal(row["guid"], &id)
		if id == profile {
			if target != nil {
				return nil, fmt.Errorf("portable profile ambiguous")
			}
			target = row
		}
	}
	if target == nil {
		return nil, fmt.Errorf("managed portable profile absent")
	}
	font := map[string]json.RawMessage{}
	if v, ok := target["font"]; ok {
		font, e = object(v)
		if e != nil {
			return nil, e
		}
	}
	sizeRaw := font["size"]
	if sizeRaw == nil {
		defaults, e := object(profiles["defaults"])
		if e != nil {
			return nil, e
		}
		base, e := object(defaults["font"])
		if e != nil {
			return nil, e
		}
		sizeRaw = base["size"]
	}
	var size float64
	if json.Unmarshal(sizeRaw, &size) != nil || size < 1 {
		return nil, fmt.Errorf("portable font size invalid")
	}
	// Keep sizes positive; the host applies its own supported font range.
	font["size"] = encoded(max(float64(1), size+float64(delta)))
	target["font"] = encoded(font)
	profiles["list"] = encoded(rows)
	doc["profiles"] = encoded(profiles)
	result, e := json.MarshalIndent(doc, "", "  ")
	if len(result) > maxSettings {
		return nil, fmt.Errorf("portable font settings too large")
	}
	return append(result, '\n'), e
}

func Adjust(ctx context.Context, path, profile string, delta int) error {
	if profile == "" || delta < -32 || delta > 32 {
		return fmt.Errorf("invalid portable font request")
	}
	root, e := os.OpenRoot(path)
	if e != nil {
		return e
	}
	defer root.Close()
	marker, e := root.Lstat(".portable")
	if e != nil || !marker.Mode().IsRegular() {
		return fmt.Errorf("private portable host required")
	}
	folder, e := root.Lstat("settings")
	if e != nil || !folder.IsDir() || folder.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("private portable settings required")
	}
	before, e := read(root, "settings/settings.json")
	if e != nil {
		return e
	}
	after, e := resized(before, profile, delta)
	if e != nil {
		return e
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	id, e := session.NewID()
	if e != nil {
		return e
	}
	tmp := "settings/.font-zoom-" + id + ".tmp"
	file, e := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer root.Remove(tmp)
	_, e = file.Write(after)
	if e == nil {
		e = file.Sync()
	}
	closed := file.Close()
	if e != nil {
		return e
	}
	if closed != nil {
		return closed
	}
	current, e := read(root, "settings/settings.json")
	if e != nil || !bytes.Equal(before, current) {
		return fmt.Errorf("portable settings edited concurrently; font unchanged")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	return root.Rename(tmp, "settings/settings.json")
}
