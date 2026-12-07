//go:build unix

package kit

import (
	"os"
	"sync"
	"syscall"
)

// POSIX record locks are per-process. Serialize goroutines as well as processes.
// Keep the empty marker so concurrent publishers always lock the same inode.
var archivePublicationMutex sync.Mutex

func lockArchivePublication(out string) (func(), error) {
	archivePublicationMutex.Lock()
	f, err := os.OpenFile(out+".publish.lock", os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		archivePublicationMutex.Unlock()
		return nil, err
	}
	lock := syscall.Flock_t{Type: syscall.F_WRLCK, Whence: 0}
	if err := syscall.FcntlFlock(f.Fd(), syscall.F_SETLK, &lock); err != nil {
		f.Close()
		archivePublicationMutex.Unlock()
		return nil, err
	}
	return func() { f.Close(); archivePublicationMutex.Unlock() }, nil
}
