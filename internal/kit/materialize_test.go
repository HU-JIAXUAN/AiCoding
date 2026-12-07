package kit

import (
	"archive/tar"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExtractTarStreamRejectsPathTraversal(t *testing.T) {
	t.Parallel()
	var payload bytes.Buffer
	writer := tar.NewWriter(&payload)
	content := []byte("escape\n")
	if err := writer.WriteHeader(&tar.Header{Name: "../escape.txt", Mode: 0o644, Size: int64(len(content))}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	destination := filepath.Join(parent, "source")
	if err := os.MkdirAll(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	err := extractTarStream(bytes.NewReader(payload.Bytes()), destination)
	if err == nil || !strings.Contains(err.Error(), "unsafe tar path") {
		t.Fatalf("path traversal was not rejected: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "escape.txt")); !os.IsNotExist(err) {
		t.Fatalf("path traversal wrote outside destination: %v", err)
	}
}

func TestVerifyReleaseSourceChecksRecursiveCheckoutsAgainstSelectedTree(t *testing.T) {
	if testing.Short() {
		t.Skip("Full exercises the recursive checkout fault matrix; Release checks the selected tree in FRESH-001")
	}
	t.Parallel()
	root := filepath.Join(t.TempDir(), "root")
	leaf := filepath.Join(t.TempDir(), "leaf")
	sub := filepath.Join(t.TempDir(), "sub")
	materializeInitRepo(t, leaf)
	materializeWrite(t, filepath.Join(leaf, "leaf.txt"), "leaf\n")
	materializeGit(t, leaf, "add", ".")
	materializeGit(t, leaf, "commit", "-m", "leaf")

	materializeInitRepo(t, sub)
	materializeWrite(t, filepath.Join(sub, "sub.txt"), "sub\n")
	materializeGit(t, sub, "add", ".")
	materializeGit(t, sub, "commit", "-m", "sub")
	materializeGit(t, sub, "-c", "protocol.file.allow=always", "submodule", "add", leaf, "nested/leaf")
	materializeGit(t, sub, "commit", "-am", "add nested leaf")

	materializeInitRepo(t, root)
	for _, file := range []string{"go.mod", "cmd/aicoding/main.go", "CHANGELOG.md", ".github/RELEASE_TEMPLATE.md"} {
		materializeWrite(t, filepath.Join(root, filepath.FromSlash(file)), "tracked\n")
	}
	materializeGit(t, root, "add", ".")
	materializeGit(t, root, "commit", "-m", "root")
	const skillsPath = "CodingKit/agents/skills"
	materializeGit(t, root, "-c", "protocol.file.allow=always", "submodule", "add", sub, skillsPath)
	materializeGit(t, root, "commit", "-am", "add submodule")
	materializeGit(t, root, "-c", "protocol.file.allow=always", "submodule", "update", "--init", "--recursive")

	tree := materializeGit(t, root, "rev-parse", "HEAD^{tree}")
	skills := filepath.Join(root, filepath.FromSlash(skillsPath))
	nested := filepath.Join(skills, "nested", "leaf")
	expectedHead := materializeGit(t, nested, "rev-parse", "HEAD")
	expectedTree := materializeGit(t, nested, "rev-parse", "HEAD^{tree}")
	ctx := context.Background()
	report := VerifyReleaseSource(ctx, root, tree)
	if !report.OK || report.SourceMode != "git-tree" || report.SourceTreeOID != tree || report.SourceManifest == nil {
		t.Fatalf("valid selected tree: %#v", report)
	}
	links := report.SourceManifest.Submodules
	if len(links) != 2 || links[0].Path != skillsPath || links[1] != (SourceSubmodule{Path: skillsPath + "/nested/leaf", CommitOID: expectedHead, TreeOID: expectedTree}) {
		t.Fatalf("recursive links: %#v", links)
	}
	reject := func(t *testing.T, target, want string) {
		t.Helper()
		result := VerifyReleaseSource(ctx, root, target)
		if result.OK || !strings.Contains(strings.Join(result.Errors, "\n"), want) {
			t.Fatalf("expected %q: %#v", want, result)
		}
	}
	t.Run("selected index and root working files", func(t *testing.T) {
		rel := "CHANGELOG.md"
		t.Cleanup(func() { materializeGit(t, root, "restore", "--staged", "--worktree", "--", rel) })
		materializeWrite(t, filepath.Join(root, rel), "staged release notes\n")
		materializeGit(t, root, "add", "--", rel)
		index := materializeGit(t, root, "write-tree")
		if report := VerifyReleaseSource(ctx, root, index); !report.OK {
			t.Fatalf("clean staged index rejected: %v", report.Errors)
		}
		reject(t, tree, "index differs from selected tree")
		materializeWrite(t, filepath.Join(root, rel), "working copy only\n")
		reject(t, index, "unstaged tracked change")
	})
	t.Run("missing release source in staged tree", func(t *testing.T) {
		materializeGit(t, root, "update-index", "--force-remove", "--", "go.mod")
		t.Cleanup(func() { materializeGit(t, root, "add", "go.mod") })
		reject(t, materializeGit(t, root, "write-tree"), "go.mod")
	})
	t.Run("untracked nested file", func(t *testing.T) {
		untracked := filepath.Join(nested, "untracked.txt")
		materializeWrite(t, untracked, "new\n")
		t.Cleanup(func() { os.Remove(untracked) })
		reject(t, tree, "dirty submodule "+skillsPath+"/nested/leaf")
	})
	t.Run("staged edit in submodule", func(t *testing.T) {
		materializeWrite(t, filepath.Join(skills, "sub.txt"), "staged\n")
		materializeGit(t, skills, "add", "sub.txt")
		t.Cleanup(func() { materializeGit(t, skills, "restore", "--staged", "--worktree", "--", "sub.txt") })
		reject(t, tree, "dirty submodule "+skillsPath)
	})
	t.Run("staged gitlink update with clean nested checkout", func(t *testing.T) {
		other := materializeGit(t, skills, "rev-parse", "HEAD")
		materializeGit(t, skills, "update-index", "--cacheinfo", "160000", other, "nested/leaf")
		t.Cleanup(func() { materializeGit(t, skills, "add", "--", "nested/leaf") })
		reject(t, tree, "dirty submodule "+skillsPath)
	})
	t.Run("different nested commit with identical tree", func(t *testing.T) {
		materializeGit(t, nested, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-m", "different pin")
		t.Cleanup(func() { materializeGit(t, nested, "checkout", "--detach", expectedHead) })
		reject(t, tree, "expected gitlink "+expectedHead)
	})
	t.Run("uninitialized nested checkout", func(t *testing.T) {
		materializeGit(t, skills, "submodule", "deinit", "--", "nested/leaf")
		t.Cleanup(func() {
			materializeGit(t, skills, "-c", "protocol.file.allow=always", "submodule", "update", "--init", "--", "nested/leaf")
		})
		t.Logf("superproject porcelain after deinit: %q", materializeGit(t, root, "status", "--porcelain=v2", "--ignore-submodules=none"))
		reject(t, tree, "resolve initialized checkout")
	})
	t.Run("missing nested checkout", func(t *testing.T) {
		saved := filepath.Join(t.TempDir(), "checkout")
		if err := os.Rename(nested, saved); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Rename(saved, nested); err != nil {
				t.Error(err)
			}
		})
		reject(t, tree, "resolve submodule "+skillsPath+"/nested/leaf")
	})
}

func TestReleaseCheckoutPathRejectsOutsideCheckout(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "root")
	outside := filepath.Join(parent, "outside")
	for _, dir := range []string{root, outside} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := releaseCheckoutPath(root, "../outside"); err == nil {
		t.Fatal("accepted a parent-relative checkout path")
	}
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd.exe", "/d", "/c", "mklink", "/J", "alias", "..\\outside")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("create checkout junction: %v: %s", err, out)
		}
	} else if err := os.Symlink(outside, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	if _, err := releaseCheckoutPath(root, "alias"); err == nil {
		t.Fatal("accepted checkout symlink to another directory")
	}
}

func materializeInitRepo(t *testing.T, repo string) {
	t.Helper()
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	initKitTestGitRepo(t, repo)
}

func materializeGit(t *testing.T, repo string, args ...string) string {
	t.Helper()
	command := exec.Command("git", args...)
	command.Dir = repo
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func materializeWrite(t *testing.T, filename, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
