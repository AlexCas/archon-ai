//go:build windows

package scaffold

import (
	"errors"
	"syscall"
)

// errPrivilegeNotHeld is ERROR_PRIVILEGE_NOT_HELD, which os.Symlink returns
// when Developer Mode is off and the process is not elevated.
const errPrivilegeNotHeld = syscall.Errno(1314)

func isPlatformSymlinkError(err error) bool {
	return errors.Is(err, errPrivilegeNotHeld)
}
