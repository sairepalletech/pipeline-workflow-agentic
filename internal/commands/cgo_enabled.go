//go:build cgo

package commands

// cgoenabled reports that CGO is available in this build.
func cgoenabled() bool { return true }
