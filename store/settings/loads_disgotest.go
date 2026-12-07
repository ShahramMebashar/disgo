//go:build disgotest

package settings

// LoadCount is how many full settings loads this process ran, for the
// one-load-per-change tests.
func LoadCount() int64 { return loads.Load() }
