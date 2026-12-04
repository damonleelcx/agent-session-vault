package platform

import (
	"os"

	"github.com/damonleelcx/agent-session-vault/internal/deny"
	"golang.org/x/sys/windows"
)

// OpenRead opens path with read, write, and delete sharing so the tool can
// still rename or replace the file. The handle is the caller's to close.
func OpenRead(path string) (*os.File, error) {
	if rule, blocked := deny.Check(path); blocked {
		return nil, deny.Refuse(path, rule)
	}
	p, err := windows.UTF16PtrFromString(longPath(path))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(
		p,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

func longPath(path string) string {
	if len(path) >= 4 && path[:4] == `\\?\` {
		return path
	}
	if len(path) >= 240 {
		return `\\?\` + path
	}
	return path
}
