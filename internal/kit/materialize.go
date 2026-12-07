package kit

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/JiaxI2/AiCoding/internal/gitx"
)

type SourceManifest struct {
	SchemaVersion       int               `json:"schemaVersion"`
	SourceMode          string            `json:"sourceMode"`
	SourceIdentity      string            `json:"sourceIdentity"`
	SuperprojectTreeOID string            `json:"superprojectTreeOID"`
	Submodules          []SourceSubmodule `json:"submodules"`
	FileCount           int               `json:"fileCount"`
}

type SourceSubmodule struct {
	Path      string `json:"path"`
	CommitOID string `json:"commitOID"`
	TreeOID   string `json:"treeOID"`
}

// VerifyReleaseSource checks the selected tree against the index, tracked
// working files and recursive submodule checkouts without exporting files.
func VerifyReleaseSource(ctx context.Context, repo, treeOID string) FreshCloneReport {
	start := time.Now()
	manifest := SourceManifest{SchemaVersion: 1, SourceMode: "git-tree"}
	root, err := filepath.Abs(repo)
	if err == nil {
		root, err = filepath.EvalSymlinks(root)
	}
	if err == nil {
		err = manifest.checkTree(ctx, root, treeOID, "", "")
	}
	if err == nil {
		sort.Slice(manifest.Submodules, func(i, j int) bool { return manifest.Submodules[i].Path < manifest.Submodules[j].Path })
		manifest.SourceIdentity, err = sourceManifestIdentity(manifest)
	}
	report := FreshCloneReport{
		SchemaVersion: 1, Profile: "Release", OK: err == nil, SourceMode: manifest.SourceMode,
		SourceRoot: repo, SourceTreeOID: manifest.SuperprojectTreeOID,
	}
	step := FreshCloneStep{Name: "source.verify", OK: report.OK, ElapsedMS: time.Since(start).Milliseconds()}
	if err != nil {
		step.Message = err.Error()
		report.Errors = []string{step.Message}
	} else {
		report.SourceManifest = &manifest
		step.Message = fmt.Sprintf("verified release tree with %d tracked files and %d pinned submodules", manifest.FileCount, len(manifest.Submodules))
	}
	report.Steps = []FreshCloneStep{step}
	return report
}

func (m *SourceManifest) checkTree(ctx context.Context, repo, rev, prefix, expectedHead string) error {
	if rev == "" || strings.HasPrefix(rev, "-") {
		return fmt.Errorf("invalid Git revision %q", rev)
	}
	// An explicit Git directory prevents discovery from walking up into the
	// superproject when a nested checkout is missing or uninitialized.
	out, err := gitx.RunContext(ctx, repo, "--git-dir=.git", "rev-parse", "HEAD", rev+"^{tree}", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("resolve initialized checkout %q: %w", repo, err)
	}
	fields := strings.SplitN(strings.TrimSuffix(out, "\n"), "\n", 3)
	if len(fields) != 3 {
		return fmt.Errorf("incomplete Git checkout identity at %q", repo)
	}
	rel, err := filepath.Rel(repo, filepath.FromSlash(fields[2]))
	if err != nil || rel != "." {
		return fmt.Errorf("checkout at %q belongs to %q", repo, fields[2])
	}
	head, tree := fields[0], fields[1]
	if prefix == "" {
		m.SuperprojectTreeOID = tree
	} else {
		if head != expectedHead {
			return fmt.Errorf("submodule %s HEAD is %s, expected gitlink %s", prefix, head, expectedHead)
		}
		m.Submodules = append(m.Submodules, SourceSubmodule{Path: prefix, CommitOID: head, TreeOID: tree})
	}
	entries, err := gitx.TreeEntriesContext(ctx, repo, tree)
	if err != nil {
		return err
	}
	if prefix == "" {
		if err := checkReleaseWorktree(ctx, repo, tree); err != nil {
			return err
		}
		if err := checkReleaseEntries(entries); err != nil {
			return err
		}
	}
	hasGitmodules, hasGitlinks := false, false
	for _, entry := range entries {
		switch entry.Type {
		case "blob":
			m.FileCount++
			if entry.Path == ".gitmodules" && (entry.Mode == "100644" || entry.Mode == "100755") {
				hasGitmodules = true
			}
		case "commit":
			hasGitlinks = true
			child, err := releaseCheckoutPath(repo, entry.Path)
			if err != nil {
				return fmt.Errorf("resolve submodule %s: %w", path.Join(prefix, entry.Path), err)
			}
			if err := m.checkTree(ctx, child, "HEAD", path.Join(prefix, entry.Path), entry.OID); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unexpected Git object type %q at %q", entry.Type, path.Join(prefix, entry.Path))
		}
	}
	if hasGitlinks && !hasGitmodules {
		return fmt.Errorf("missing tracked %s for the selected gitlinks", path.Join(prefix, ".gitmodules"))
	}
	if prefix != "" {
		// Nested checkouts have been checked individually. Git must still
		// report staged gitlink updates, tracked edits and untracked files.
		out, err := gitx.RunContext(ctx, repo, "--no-optional-locks", "--git-dir=.git", "status", "--porcelain=v1", "-z", "--untracked-files=normal", "--ignore-submodules=dirty")
		if err != nil {
			return fmt.Errorf("inspect submodule %s: %w", prefix, err)
		}
		if out != "" {
			first, _, _ := strings.Cut(out, "\x00")
			return fmt.Errorf("dirty submodule %s: %q", prefix, first)
		}
	}
	return nil
}

// Compare with the selected index tree and use Git's checkout rules for working
// files (including text/EOL conversion). The recursive verifier owns gitlinks.
func checkReleaseWorktree(ctx context.Context, repo, tree string) error {
	if tree == "" || strings.HasPrefix(tree, "-") {
		return fmt.Errorf("invalid release source tree %q", tree)
	}
	out, err := gitx.RunContext(ctx, repo, "--no-optional-locks", "diff", "--cached", "--no-ext-diff",
		"--name-only", "--no-renames", "-z", "--ignore-submodules=none", tree, "--")
	if err != nil {
		return fmt.Errorf("compare release tree with index: %w", err)
	}
	if out != "" {
		first, _, _ := strings.Cut(out, "\x00")
		return fmt.Errorf("release index differs from selected tree at %q", first)
	}
	out, err = gitx.RunContext(ctx, repo, "--no-optional-locks", "diff", "--no-ext-diff",
		"--name-only", "--no-renames", "-z", "--ignore-submodules=all", "--")
	if err != nil {
		return fmt.Errorf("compare tracked worktree with release index: %w", err)
	}
	if out != "" {
		first, _, _ := strings.Cut(out, "\x00")
		return fmt.Errorf("unstaged tracked change in release worktree at %q", first)
	}
	return nil
}

func checkReleaseEntries(entries []gitx.TreeEntry) error {
	required := map[string]string{
		"go.mod":                      "blob",
		"cmd/aicoding/main.go":        "blob",
		"CHANGELOG.md":                "blob",
		".github/RELEASE_TEMPLATE.md": "blob",
		"CodingKit/agents/skills":     "commit",
	}
	for _, entry := range entries {
		if required[entry.Path] == entry.Type && entry.Mode != "120000" {
			delete(required, entry.Path)
		}
	}
	if len(required) != 0 {
		var missing []string
		for name := range required {
			missing = append(missing, name)
		}
		sort.Strings(missing)
		return fmt.Errorf("missing required entries in release tree: %s", strings.Join(missing, ", "))
	}
	return nil
}

func releaseCheckoutPath(repo, name string) (string, error) {
	local := filepath.FromSlash(name)
	if !fs.ValidPath(name) || name == "." || !filepath.IsLocal(local) || filepath.ToSlash(local) != name {
		return "", fmt.Errorf("invalid gitlink path %q", name)
	}
	child := filepath.Join(repo, local)
	resolved, err := filepath.EvalSymlinks(child)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(child, resolved)
	if err != nil || rel != "." {
		return "", fmt.Errorf("checkout path %q redirects to %q", child, resolved)
	}
	return child, nil
}

func extractGitArchive(ctx context.Context, repo, rev, destination string) error {
	reader, writer := io.Pipe()
	archiveDone := make(chan error, 1)
	go func() {
		err := gitx.Archive(ctx, repo, rev, writer)
		_ = writer.CloseWithError(err)
		archiveDone <- err
	}()
	extractErr := extractTarStream(reader, destination)
	if extractErr != nil {
		_ = reader.CloseWithError(extractErr)
		<-archiveDone
		return fmt.Errorf("tar extract: %w", extractErr)
	}
	_, drainErr := io.Copy(io.Discard, reader)
	_ = reader.Close()
	archiveErr := <-archiveDone
	if drainErr != nil {
		return fmt.Errorf("drain tar stream: %w", drainErr)
	}
	if archiveErr != nil {
		return archiveErr
	}
	return nil
}

func extractTarStream(reader io.Reader, destination string) error {
	archive := tar.NewReader(reader)
	for {
		header, err := archive.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read header: %w", err)
		}
		if header.Typeflag == tar.TypeXHeader || header.Typeflag == tar.TypeXGlobalHeader {
			continue
		}
		target, err := tarTarget(destination, header.Name)
		if err != nil {
			return err
		}
		mode := os.FileMode(header.Mode) & os.ModePerm
		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, mode); err != nil {
				return fmt.Errorf("create directory %s: %w", header.Name, err)
			}
		case tar.TypeReg, 0:
			if err := writeTarFile(target, mode, archive); err != nil {
				return fmt.Errorf("write file %s: %w", header.Name, err)
			}
		case tar.TypeSymlink:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return fmt.Errorf("create symlink parent %s: %w", header.Name, err)
			}
			if runtime.GOOS == "windows" {
				if err := os.WriteFile(target, []byte(header.Linkname), mode); err != nil {
					return fmt.Errorf("write symlink payload %s: %w", header.Name, err)
				}
			} else if err := os.Symlink(header.Linkname, target); err != nil {
				return fmt.Errorf("create symlink %s: %w", header.Name, err)
			}
		default:
			return fmt.Errorf("unsupported tar entry type %d at %s", header.Typeflag, header.Name)
		}
	}
}

func tarTarget(destination, name string) (string, error) {
	clean := path.Clean(name)
	if clean == "." || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("unsafe tar path %q", name)
	}
	target := filepath.Join(destination, filepath.FromSlash(clean))
	relative, err := filepath.Rel(destination, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("tar path escapes destination %q", name)
	}
	return target, nil
}

func writeTarFile(target string, mode os.FileMode, reader io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if runtime.GOOS != "windows" {
		return os.Chmod(target, mode)
	}
	return nil
}

func sourceManifestIdentity(manifest SourceManifest) (string, error) {
	payload, err := json.Marshal(struct {
		SuperprojectTreeOID string            `json:"superprojectTreeOID"`
		Submodules          []SourceSubmodule `json:"submodules"`
	}{manifest.SuperprojectTreeOID, manifest.Submodules})
	if err != nil {
		return "", fmt.Errorf("encode source identity: %w", err)
	}
	digest := sha256.Sum256(payload)
	return fmt.Sprintf("sha256:%x", digest), nil
}
