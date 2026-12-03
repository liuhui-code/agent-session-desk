package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const repoURL = "https://github.com/liuhui-code/agent-session-desk/releases/download/"
const apiURL = "https://api.github.com/repos/liuhui-code/agent-session-desk/releases/tags/"

type Client struct {
	HTTP   *http.Client
	limits *downloadPolicy
}
type asset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	State  string `json:"state"`
	Digest string `json:"digest"`
	URL    string `json:"browser_download_url"`
}

func (c Client) assets(ctx context.Context, tag string) (asset, asset, error) {
	var zero asset
	if !tagPattern.MatchString(tag) {
		return zero, zero, fmt.Errorf("explicit published tag required")
	}
	ctx, cancel := context.WithTimeoutCause(ctx, c.policy().metadata, errDownloadStage)
	defer cancel()
	body, err := c.get(ctx, apiURL+tag, "metadata", -1)
	if err != nil {
		return zero, zero, err
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, 256*1024+1))
	if err != nil {
		return zero, zero, err
	}
	if len(b) > 256*1024 {
		return zero, zero, body.fail("verify", "release metadata exceeds bound", nil)
	}
	var v struct {
		Tag    string  `json:"tag_name"`
		Draft  bool    `json:"draft"`
		Assets []asset `json:"assets"`
	}
	if json.Unmarshal(b, &v) != nil || v.Draft || v.Tag != tag {
		return zero, zero, body.fail("verify", "published release identity mismatch", nil)
	}
	var manifest, program asset
	for _, a := range v.Assets {
		switch a.Name {
		case "asd-update.json":
			if manifest.Name != "" {
				return zero, zero, body.fail("verify", "duplicate update asset", nil)
			}
			manifest = a
		case "asd-windows-amd64.exe":
			if program.Name != "" {
				return zero, zero, body.fail("verify", "duplicate product asset", nil)
			}
			program = a
		}
	}
	for _, a := range []asset{manifest, program} {
		limit := MaxProductBytes
		if a.Name == "asd-update.json" {
			limit = MaxManifestBytes
		}
		hash, ok := strings.CutPrefix(a.Digest, "sha256:")
		if a.State != "uploaded" || a.Size < 1 || a.Size > limit || !ok || !digest(hash, 32) || a.URL != repoURL+tag+"/"+a.Name {
			return zero, zero, body.fail("verify", "release lacks supported update assets or verified digests", nil)
		}
	}
	return manifest, program, nil
}
func (e Engine) Download(ctx context.Context, tag string, c Client) error {
	ctx, cancel := context.WithTimeoutCause(ctx, c.policy().total, errDownloadTotal)
	defer cancel()
	return e.locked(ctx, func(f *files) error {
		if err := noIntent(f); err != nil {
			return err
		}
		if err := absent(f, work+"/pending.json"); err != nil {
			return err
		}
		manifest, program, err := c.assets(ctx, tag)
		if err != nil {
			return err
		}
		manifestCtx, stop := context.WithTimeoutCause(ctx, c.policy().manifest, errDownloadStage)
		body, err := c.get(manifestCtx, manifest.URL, "manifest", manifest.Size)
		defer stop()
		if err != nil {
			return err
		}
		b, readErr := io.ReadAll(io.LimitReader(body, MaxManifestBytes+1))
		body.Close()
		stop()
		if readErr != nil {
			return readErr
		}
		if int64(len(b)) != manifest.Size || "sha256:"+hashBytes(b) != manifest.Digest {
			return body.fail("verify", "update manifest hash/size mismatch", nil)
		}
		var contract Contract
		if decode(b, &contract) != nil || contract.Validate() != nil || contract.Tag != tag || contract.SHA256 != "" && "sha256:"+contract.SHA256 != program.Digest || contract.Size != program.Size {
			return body.fail("verify", "update contract differs from release assets", nil)
		}
		product, err := c.get(ctx, program.URL, "program", program.Size)
		if err != nil {
			return err
		}
		defer product.Close()
		err = e.stage(ctx, f, contract, product)
		if err == nil {
			return nil
		}
		var network *DownloadError
		if errors.As(err, &network) {
			return err
		}
		if ctx.Err() != nil {
			return requestFailure(ctx, "program", "verify", product.host, product.attempt, err)
		}
		if errors.Is(err, errProductIntegrity) {
			return product.fail("verify", "size/SHA256 mismatch", nil)
		}
		if errors.Is(err, errDownloadBound) {
			return product.fail("verify", "response exceeds declared size", nil)
		}
		return product.fail("stage", "staging rejected", nil)
	})
}
