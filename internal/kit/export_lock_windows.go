package kit

import (
	"os"
	"syscall"
)

// Share mode zero gives one publisher the handle. Windows removes the marker
// when the last handle closes, including when the publishing process is killed.
func lockArchivePublication(out string) (func(), error) {
	name := out + ".publish.lock"
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	const deleteAccess = 0x00010000
	const deleteOnClose = 0x04000000
	handle, err := syscall.CreateFile(path, syscall.GENERIC_WRITE|deleteAccess, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL|deleteOnClose, 0)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), name)
	return func() { file.Close() }, nil
}
