// Package emoji embeds the standard emoji database of the discourse-emojis
// gem (1.0.48, MIT licensed, https://github.com/discourse/discourse-emojis)
// that the pinned reference loads: emojis.json (name and code points),
// tonable_emojis.json and aliases.json, copied from its dist/ directory.
package emoji

import "embed"

// Files holds emojis.json, tonable_emojis.json and aliases.json.
//
//go:embed *.json
var Files embed.FS
