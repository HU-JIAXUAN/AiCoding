package kit

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestValidateExportCommandRejectsMissingInclude(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	entry := RegistryKit{ID: "bad-export"}
	manifest := Manifest{ID: entry.ID, Version: "0.1.0"}
	command := CommandDef{Include: []string{"does-not-exist/**"}, OutputName: "${kitId}-${version}.zip"}
	if err := ValidateExportCommand(repo, entry, manifest, command); err == nil || !strings.Contains(err.Error(), "does-not-exist/**") {
		t.Fatalf("missing export include was not reported: %v", err)
	}
}

func TestExportArchivePublishesMatchingChecksums(t *testing.T) {
	repo := t.TempDir()
	names := []string{"body.txt", "preview.png"}
	content := []byte("export fixture\r\n\x00\x01")
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(repo, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(repo, "dist", "bundle.zip")
	sha, err := exportArchive(repo, out, names, &BundleManifest{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	archiveBytes, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	wantSHA := fmt.Sprintf("%x", sha256.Sum256(archiveBytes))
	checksum, err := os.ReadFile(out + ".sha256")
	if err != nil || sha != wantSHA || string(checksum) != wantSHA+"  bundle.zip\n" {
		t.Fatalf("inconsistent ZIP checksum: %s, %q, %v", sha, checksum, err)
	}
	manifestBytes, err := os.ReadFile(out + ".manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest BundleManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Sha256 != sha || len(z.File) != len(names) || len(manifest.Files) != len(names) {
		t.Fatalf("incorrect archive or manifest: %+v", manifest)
	}
	for i, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		payload, err := io.ReadAll(r)
		r.Close()
		if err != nil || !bytes.Equal(payload, content) || f.Name != names[i] {
			t.Fatalf("unexpected ZIP content for %s: %v", f.Name, err)
		}
		want := FileManifestEntry{Path: f.Name, Size: int64(len(content)), SHA256: fmt.Sprintf("%x", sha256.Sum256(content))}
		if manifest.Files[i] != want {
			t.Fatalf("manifest entry %+v, want %+v", manifest.Files[i], want)
		}
	}
}

func TestExportArchiveFailurePreservesPreviousPackage(t *testing.T) {
	repo := t.TempDir()
	out := filepath.Join(repo, "bundle.zip")
	for _, file := range []string{"file.txt", "bundle.zip", "bundle.zip.sha256"} {
		if err := os.WriteFile(filepath.Join(repo, file), []byte(file), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Block the second sidecar after the checksum replacement has succeeded.
	if err := os.Mkdir(out+".manifest.json", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"missing", "file.txt"} {
		if _, err := exportArchive(repo, out, []string{name}, &BundleManifest{}, nil); err == nil {
			t.Fatalf("expected export of %s to fail", name)
		}
		for _, file := range []string{"bundle.zip", "bundle.zip.sha256"} {
			b, err := os.ReadFile(filepath.Join(repo, file))
			if err != nil || string(b) != file {
				t.Fatalf("previous file %s changed: %q, %v", file, b, err)
			}
		}
	}
	if err := os.Remove(out + ".manifest.json"); err != nil {
		t.Fatal(err)
	}
	if _, err := exportArchive(repo, out, []string{"file.txt"}, &BundleManifest{}, nil); err != nil {
		t.Fatalf("retry: %v", err)
	}
	paths, err := filepath.Glob(filepath.Join(repo, ".export-*"))
	if err != nil || len(paths) != 0 {
		t.Fatalf("staging directories after export: %v, %v", paths, err)
	}
}

func TestExportPublisherCanRecoverAfterProcessExit(t *testing.T) {
	const key = "AICODING_TEST_EXPORT_LOCK_TARGET"
	if out := os.Getenv(key); out != "" {
		unlock, err := lockArchivePublication(out)
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()
		fmt.Println("locked")
		time.Sleep(time.Minute)
		return
	}
	out := filepath.Join(t.TempDir(), "bundle.zip")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestExportPublisherCanRecoverAfterProcessExit$")
	// The child is killed before its TestMain can run teardown.
	workspace := filepath.Dir(out)
	child.Env = append(os.Environ(), key+"="+out, "TMP="+workspace, "TEMP="+workspace, "TMPDIR="+workspace)
	child.Stderr = os.Stderr
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if child.ProcessState == nil {
			child.Process.Kill()
			child.Wait()
		}
	})
	if ready, err := bufio.NewReader(stdout).ReadString('\n'); err != nil || strings.TrimSpace(ready) != "locked" {
		t.Fatalf("child lock acquisition: %q, %v", ready, err)
	}
	if unlock, err := lockArchivePublication(out); err == nil {
		unlock()
		t.Fatal("second publisher acquired a live lock")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	child.Wait()
	unlock, err := lockArchivePublication(out)
	if err != nil {
		t.Fatalf("could not reacquire after killing publisher: %v", err)
	}
	unlock()
}

func TestExportUsesRawIndexNamesAndRequiresSelectedFiles(t *testing.T) {
	repo := t.TempDir()
	initKitTestGitRepo(t, repo)
	name := " space-中文.txt"
	if err := os.WriteFile(filepath.Join(repo, name), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	pinGit(t, repo, "add", "--", name)
	pinGit(t, repo, "update-index", "--add", "--cacheinfo", "160000,1111111111111111111111111111111111111111,submodule")
	pkg, err := ExportBundle(repo, "test")
	if err != nil || len(pkg.Files) != 1 || pkg.Files[0].Path != name || pkg.ExcludedFilesCount != 1 {
		t.Fatalf("exported files %+v, excluded %d: %v", pkg.Files, pkg.ExcludedFilesCount, err)
	}
	if err := os.Remove(filepath.Join(repo, name)); err != nil {
		t.Fatal(err)
	}
	if _, err := ExportBundle(repo, "test"); err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing tracked input: %v", err)
	}
	cmd := CommandDef{Include: []string{name}}
	if err := ValidateExportCommand(repo, RegistryKit{ID: "test"}, Manifest{}, cmd); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing input in dry run: %v", err)
	}
}

func TestParallelExportMatchesSerialZipAndManifest(t *testing.T) {
	repo, stage := t.TempDir(), t.TempDir()
	rels := []string{"empty", "含 空格.txt", "binary", "another", "final"}
	for i, name := range rels {
		if err := os.WriteFile(filepath.Join(repo, name), bytes.Repeat([]byte{0, byte(i), 0xff}, i*21000), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var serial, parallel bytes.Buffer
	want := BundleManifest{Files: make([]FileManifestEntry, len(rels))}
	got := BundleManifest{Files: make([]FileManifestEntry, len(rels))}
	one := zip.NewWriter(&serial)
	if err := writeArchiveEntries(repo, rels, &want, one, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := one.Close(); err != nil {
		t.Fatal(err)
	}
	many := zip.NewWriter(&parallel)
	if err := writeParallelEntries(repo, stage, rels, &got, many, 3); err != nil {
		t.Fatal(err)
	}
	if err := many.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(serial.Bytes(), parallel.Bytes()) || !slices.Equal(want.Files, got.Files) {
		t.Fatal("parallel export changed the ZIP bytes or manifest")
	}
	if err := os.Remove(filepath.Join(repo, rels[1])); err != nil {
		t.Fatal(err)
	}
	if err := writeParallelEntries(repo, stage, rels, &got, zip.NewWriter(io.Discard), 3); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing input did not fail the export: %v", err)
	}
	if remaining, err := os.ReadDir(stage); err != nil || len(remaining) != 0 {
		t.Fatalf("unreleased temporary ZIPs: %v, %v", remaining, err)
	}
}

func TestExportReleaseBundleBindsSelectedIndex(t *testing.T) {
	repo := t.TempDir()
	initKitTestGitRepo(t, repo)
	path := filepath.Join(repo, "entry.txt")
	materializeWrite(t, filepath.Join(repo, ".gitattributes"), "entry.txt text eol=crlf\n")
	materializeWrite(t, path, "original\r\n")
	pinGit(t, repo, "add", ".")
	pinGit(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-m", "base")
	head := strings.TrimSpace(pinGit(t, repo, "rev-parse", "HEAD"))
	tree := strings.TrimSpace(pinGit(t, repo, "rev-parse", "HEAD^{tree}"))
	ctx := context.Background()
	readManifest := func(result PackageResult, err error) BundleManifest {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		body, err := os.ReadFile(result.ManifestFile)
		if err != nil {
			t.Fatal(err)
		}
		var manifest BundleManifest
		if err := json.Unmarshal(body, &manifest); err != nil {
			t.Fatal(err)
		}
		return manifest
	}
	clean := readManifest(ExportReleaseBundle(ctx, repo, "test", tree))
	if clean.GitCommit != head || clean.GitTree != tree {
		t.Fatalf("committed source identity: %+v", clean)
	}
	materializeWrite(t, path, "staged\r\n")
	pinGit(t, repo, "add", "entry.txt")
	index := strings.TrimSpace(pinGit(t, repo, "write-tree"))
	staged := readManifest(ExportReleaseBundle(ctx, repo, "test", index))
	if staged.GitCommit != "" || staged.GitTree != index || staged.Files[1].SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte("staged\r\n"))) {
		t.Fatalf("staged source identity or checkout bytes: %+v", staged)
	}
	materializeWrite(t, path, "unstaged\r\n")
	if _, err := ExportReleaseBundle(ctx, repo, "test", index); err == nil || !strings.Contains(err.Error(), "unstaged tracked change") {
		t.Fatalf("release accepted a changed checkout: %v", err)
	}
	prior, err := os.ReadFile(filepath.Join(repo, "dist", staged.PackageFile))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(prior)) != staged.Sha256 {
		t.Fatalf("rejected release changed the previous ZIP: %v", err)
	}
	direct := readManifest(ExportBundle(repo, "test"))
	if direct.GitCommit != head || direct.GitTree != "" || direct.Files[1].SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte("unstaged\r\n"))) {
		t.Fatalf("direct export snapshot changed: %+v", direct)
	}
}
