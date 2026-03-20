//go:build !cgo

package commands

// cgoenabled reports that CGO is not available in this build.
func cgoenabled() bool { return false }
