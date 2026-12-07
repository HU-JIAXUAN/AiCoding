package validationevidence

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestRenameReportDirWithWindowsHandle(t *testing.T) {
	for _, name := range []string{"released", "held"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			staged, final := filepath.Join(root, "staged"), filepath.Join(root, "final")
			if err := os.Mkdir(staged, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(staged, "report.md"), []byte("report"), 0o644); err != nil {
				t.Fatal(err)
			}
			path, err := syscall.UTF16PtrFromString(staged)
			if err != nil {
				t.Fatal(err)
			}
			handle, err := syscall.CreateFile(path, syscall.GENERIC_READ,
				syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING,
				syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
			if err != nil {
				t.Fatal(err)
			}
			lock := os.NewFile(uintptr(handle), staged)
			t.Cleanup(func() { lock.Close() })
			if err := os.Rename(staged, final); err == nil {
				t.Fatal("directory renamed while its handle denied delete sharing")
			}
			if name == "held" {
				if err := renameReportDir(staged, final); err == nil {
					t.Fatal("published a directory with an outstanding lock")
				}
				if _, err := os.Stat(final); !os.IsNotExist(err) {
					t.Fatalf("final directory after failed publication: %v", err)
				}
				return
			}
			closed := make(chan error, 1)
			time.AfterFunc(60*time.Millisecond, func() { closed <- lock.Close() })
			err = renameReportDir(staged, final)
			if closeErr := <-closed; closeErr != nil {
				t.Fatal(closeErr)
			}
			if err != nil {
				t.Fatalf("publish after lock release: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(final, "report.md"))
			if err != nil || string(data) != "report" {
				t.Fatalf("published report = %q, %v", data, err)
			}
		})
	}
}
