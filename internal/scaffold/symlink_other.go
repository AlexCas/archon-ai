//go:build !windows

package scaffold

func isPlatformSymlinkError(error) bool { return false }
