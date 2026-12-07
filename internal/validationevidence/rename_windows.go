package validationevidence

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows can deny a directory rename while another process holds a handle
// to the directory or one of its files without delete sharing.
func renameReportDir(staged, final string) error {
	const (
		sharingViolation syscall.Errno = 32
		lockViolation    syscall.Errno = 33
	)
	for delay := 10 * time.Millisecond; ; delay *= 2 {
		err := os.Rename(staged, final)
		if err == nil || delay > 640*time.Millisecond {
			return err
		}
		if !errors.Is(err, syscall.ERROR_ACCESS_DENIED) && !errors.Is(err, sharingViolation) && !errors.Is(err, lockViolation) {
			return err
		}
		// A competing publisher can win between attempts. Let the caller
		// validate the existing bundle before using it.
		if _, statErr := os.Lstat(final); statErr == nil {
			return err
		}
		time.Sleep(delay)
	}
}
