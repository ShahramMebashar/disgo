package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views is the embedded views tree.
var Views, _ = fs.Sub(files, "views")
