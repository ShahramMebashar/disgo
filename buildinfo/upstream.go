package buildinfo

// The pinned upstream release Disgo ports (ADR 0003). The layout reports it
// where the reference reports its own version and commit (the generator meta
// and the Ember config), so the vendored client sees the version it was
// built for.
const (
	UpstreamVersion = "2026.12.0-latest"
	UpstreamCommit  = "b69b9c02e63f78d44c1598919081d0e6406abf4f"
)
