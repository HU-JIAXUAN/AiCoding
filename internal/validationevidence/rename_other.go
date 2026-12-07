//go:build !windows

package validationevidence

import "os"

func renameReportDir(staged, final string) error {
	return os.Rename(staged, final)
}
