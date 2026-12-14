// Package psreadline embeds the unmodified official package and its license.
// Source, exact archive hash and member hashes are recorded in source.json.
package psreadline

import "embed"

//go:embed PSReadLine.2.4.5.nupkg
var Assets embed.FS

const ArchiveName = "PSReadLine.2.4.5.nupkg"
const SHA256 = "cb9390e9733208456c234a7971d1ec4a917886c239502aab68f4b71aa4bba235"
