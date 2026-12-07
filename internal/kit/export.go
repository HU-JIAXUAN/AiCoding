package kit

import (
	"archive/zip"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JiaxI2/AiCoding/internal/gitx"
	"github.com/JiaxI2/AiCoding/internal/platform"
)

type ExportOptions struct {
	Zip    bool `json:"zip"`
	DryRun bool `json:"dryRun"`
}

type PackageResult struct {
	OK                 bool                `json:"ok"`
	Status             string              `json:"status"`
	PackageFile        string              `json:"packageFile,omitempty"`
	ManifestFile       string              `json:"manifestFile,omitempty"`
	Sha256File         string              `json:"sha256File,omitempty"`
	Sha256             string              `json:"sha256,omitempty"`
	IncludedFilesCount int                 `json:"includedFilesCount"`
	ExcludedFilesCount int                 `json:"excludedFilesCount"`
	MissingIncludes    []string            `json:"missingIncludes,omitempty"`
	Files              []FileManifestEntry `json:"files,omitempty"`
}

type FileManifestEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type BundleManifest struct {
	SchemaVersion int                 `json:"schemaVersion"`
	Name          string              `json:"name"`
	Version       string              `json:"version"`
	GeneratedAt   time.Time           `json:"generatedAt"`
	GitCommit     string              `json:"gitCommit"`
	GitTree       string              `json:"gitTree,omitempty"`
	GitBranch     string              `json:"gitBranch"`
	PackageFile   string              `json:"packageFile"`
	Sha256        string              `json:"sha256"`
	Files         []FileManifestEntry `json:"files"`
}

func ExportKit(repo string, entry RegistryKit, manifest Manifest, command CommandDef, opts ExportOptions) (PackageResult, error) {
	include := command.Include
	if len(include) == 0 {
		return PackageResult{OK: false, Status: "failed"}, errorsf("%s export include is empty", entry.ID)
	}
	files, missing, excluded, err := collectPackageFiles(repo, include, command.Exclude)
	if err != nil {
		return PackageResult{OK: false, Status: "failed"}, err
	}
	result := PackageResult{OK: len(missing) == 0, Status: "ok", IncludedFilesCount: len(files), ExcludedFilesCount: len(excluded), MissingIncludes: missing}
	if len(missing) > 0 {
		result.Status = "missing"
		return result, errorsf("export include paths did not match: %s", strings.Join(missing, ", "))
	}
	if opts.DryRun {
		for _, rel := range files {
			info, err := os.Stat(platform.RepoPath(repo, rel))
			if err != nil || !info.Mode().IsRegular() {
				if err == nil {
					err = errors.New("not a regular file")
				}
				result.OK, result.Status = false, "failed"
				return result, fmt.Errorf("export input %s: %w", rel, err)
			}
		}
		result.Status = "dry-run"
		return result, nil
	}
	outName := resolveTokens(command.OutputName, entry.ID, manifest.Version)
	if outName == "" {
		outName = entry.ID + "-" + manifest.Version + ".zip"
	}
	out := platform.RepoPath(repo, filepath.ToSlash(filepath.Join(".aicoding", "packages", outName)))
	sha, err := exportArchive(repo, out, files, nil, nil)
	if err != nil {
		result.OK, result.Status = false, "failed"
		return result, err
	}
	result.PackageFile = out
	result.Sha256File = out + ".sha256"
	result.Sha256 = sha
	return result, nil
}

// ValidateExportCommand reuses the real dry-run collector without creating a ZIP.
func ValidateExportCommand(repo string, entry RegistryKit, manifest Manifest, command CommandDef) error {
	if _, err := ExportKit(repo, entry, manifest, command, ExportOptions{DryRun: true}); err != nil {
		return err
	}
	output := resolveTokens(command.OutputName, entry.ID, manifest.Version)
	if output == "" {
		output = entry.ID + "-" + manifest.Version + ".zip"
	}
	if strings.Contains(output, "${") {
		return errorsf("%s export outputName has an unresolved token: %s", entry.ID, output)
	}
	return nil
}

func ExportBundle(repo string, version string) (PackageResult, error) {
	return exportBundle(context.Background(), repo, version, "")
}

// ExportReleaseBundle publishes the working files only while they match the
// index tree selected by Release verification. Direct export accepts snapshots.
func ExportReleaseBundle(ctx context.Context, repo, version, treeOID string) (PackageResult, error) {
	if treeOID == "" || strings.HasPrefix(treeOID, "-") {
		return PackageResult{}, errors.New("release export requires a selected index tree")
	}
	return exportBundle(ctx, repo, version, treeOID)
}

func exportBundle(ctx context.Context, repo, version, releaseTree string) (PackageResult, error) {
	if version == "" {
		version = readConfigVersion(repo)
	}
	if version == "" {
		version = "0.1.0"
	}
	files, excluded, err := collectRepoFiles(repo)
	if err != nil {
		return PackageResult{}, err
	}
	name := fmt.Sprintf("aicoding-kit-%s.zip", version)
	out := platform.RepoPath(repo, filepath.ToSlash(filepath.Join("dist", name)))
	manifestFile := out + ".manifest.json"
	shaFile := out + ".sha256"
	branch, _ := gitx.RunContext(ctx, repo, "branch", "--show-current")
	manifest := BundleManifest{SchemaVersion: 1, Name: "AiCoding", Version: version, GeneratedAt: time.Now().UTC(), GitBranch: strings.TrimSpace(branch), PackageFile: filepath.Base(out)}
	var beforePublish func() error
	if releaseTree == "" {
		// Direct export retains its worktree snapshot and HEAD metadata.
		commit, _ := gitx.Run(repo, "rev-parse", "HEAD")
		manifest.GitCommit = strings.TrimSpace(commit)
	} else {
		head, err := gitx.RunContext(ctx, repo, "rev-parse", "HEAD", "HEAD^{tree}", releaseTree+"^{tree}")
		if err != nil {
			return PackageResult{}, fmt.Errorf("resolve release source metadata: %w", err)
		}
		ids := strings.Fields(head)
		if len(ids) != 3 || ids[2] != releaseTree {
			return PackageResult{}, fmt.Errorf("invalid release tree OID %q", releaseTree)
		}
		manifest.GitTree = releaseTree
		if ids[1] == releaseTree {
			manifest.GitCommit = ids[0]
		}
		// FRESH verifies before export. Recheck after reading files and before
		// replacing the last successful ZIP and sidecars.
		beforePublish = func() error { return checkReleaseWorktree(ctx, repo, releaseTree) }
	}
	sha, err := exportArchive(repo, out, files, &manifest, beforePublish)
	if err != nil {
		return PackageResult{}, err
	}
	return PackageResult{OK: true, Status: "ok", PackageFile: out, ManifestFile: manifestFile, Sha256File: shaFile, Sha256: sha, IncludedFilesCount: len(files), ExcludedFilesCount: len(excluded), Files: manifest.Files}, nil
}

func collectRepoFiles(repo string) ([]string, []string, error) {
	out, err := gitx.Run(repo, "ls-files", "--stage", "-z")
	if err != nil {
		return nil, nil, err
	}
	files := []string{}
	excluded := []string{}
	for _, record := range strings.Split(out, "\x00") {
		if record == "" {
			continue
		}
		meta, rel, ok := strings.Cut(record, "\t")
		fields := strings.Fields(meta)
		if !ok || rel == "" || len(fields) != 3 {
			return nil, nil, fmt.Errorf("invalid git ls-files --stage record %q", record)
		}
		if fields[2] != "0" {
			return nil, nil, fmt.Errorf("cannot export unmerged index entry %q", rel)
		}
		if fields[0] == "160000" || shouldExcludeBundlePath(rel) {
			excluded = append(excluded, rel)
			continue
		}
		files = append(files, rel)
	}
	sort.Strings(files)
	sort.Strings(excluded)
	return files, excluded, nil
}

func shouldExcludeBundlePath(rel string) bool {
	lower := strings.ToLower(filepath.ToSlash(rel))
	prefixes := []string{".git", "bin", ".aicoding/packages", ".aicoding/state", ".aicoding/tmp", ".aicoding/cache", ".aicoding/reports", ".agentpatch", ".ai-debug-repair", ".pytest_cache", "node_modules", ".venv", "venv"}
	for _, p := range prefixes {
		if lower == p || strings.HasPrefix(lower, p+"/") {
			return true
		}
	}
	if strings.HasPrefix(lower, "dist/aicoding-kit-") && (strings.HasSuffix(lower, ".zip") || strings.Contains(lower, ".zip.")) {
		return true
	}
	if strings.Contains(lower, "/__pycache__/") || strings.HasSuffix(lower, "/__pycache__") {
		return true
	}
	return false
}

func collectPackageFiles(repo string, include, exclude []string) ([]string, []string, []string, error) {
	set := map[string]bool{}
	missing := []string{}
	excluded := []string{}
	all, _, err := collectRepoFiles(repo)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, pattern := range include {
		matched := false
		for _, rel := range all {
			if globMatch(pattern, rel) {
				set[rel] = true
				matched = true
			}
		}
		if !matched {
			missing = append(missing, pattern)
		}
	}
	files := []string{}
	for rel := range set {
		isExcluded := false
		for _, pattern := range exclude {
			if globMatch(pattern, rel) {
				isExcluded = true
				break
			}
		}
		if isExcluded {
			excluded = append(excluded, rel)
		} else {
			files = append(files, rel)
		}
	}
	sort.Strings(files)
	sort.Strings(missing)
	sort.Strings(excluded)
	return files, missing, excluded, nil
}

func globMatch(pattern, rel string) bool {
	pattern = strings.TrimPrefix(filepath.ToSlash(pattern), "./")
	rel = filepath.ToSlash(rel)
	if strings.HasSuffix(pattern, "/**") {
		base := strings.TrimSuffix(pattern, "/**")
		return rel == base || strings.HasPrefix(rel, base+"/")
	}
	if !strings.ContainsAny(pattern, "*?") {
		return rel == pattern || strings.HasPrefix(rel, strings.TrimSuffix(pattern, "/")+"/")
	}
	regex := globRegex(pattern)
	matched, _ := filepath.Match(regex, rel)
	if matched {
		return true
	}
	return simpleGlob(pattern, rel)
}

func simpleGlob(pattern, rel string) bool {
	parts := strings.Split(pattern, "**")
	pos := 0
	for _, part := range parts {
		part = strings.Trim(part, "/")
		if part == "" {
			continue
		}
		idx := strings.Index(rel[pos:], part)
		if idx < 0 {
			return false
		}
		pos += idx + len(part)
	}
	if strings.HasPrefix(pattern, "**/") {
		return true
	}
	return strings.HasPrefix(rel, strings.TrimSuffix(parts[0], "/"))
}

func globRegex(pattern string) string { return strings.ReplaceAll(pattern, "**", "*") }

// Stage the complete export before replacing any visible output.
func exportArchive(repo, out string, rels []string, manifest *BundleManifest, beforePublish func() error) (_ string, err error) {
	dir, name := filepath.Dir(out), filepath.Base(out)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stage, err := os.MkdirTemp(dir, ".export-*")
	if err != nil {
		return "", err
	}
	defer func() {
		if !errors.Is(err, errExportRollback) {
			os.RemoveAll(stage)
		}
	}()
	sha, err := writeArchive(repo, filepath.Join(stage, name), rels, manifest)
	if err != nil {
		return "", err
	}
	sidecars := []string{".sha256"}
	if err := os.WriteFile(filepath.Join(stage, name+".sha256"), []byte(fmt.Sprintf("%s  %s\n", sha, name)), 0o644); err != nil {
		return "", err
	}
	if manifest != nil {
		manifest.Sha256 = sha
		b, err := json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(stage, name+".manifest.json"), append(b, '\n'), 0o644); err != nil {
			return "", err
		}
		sidecars = append(sidecars, ".manifest.json")
	}
	if beforePublish != nil {
		if err := beforePublish(); err != nil {
			return "", err
		}
	}
	if err := publishArchive(stage, out, sidecars); err != nil {
		return "", err
	}
	return sha, nil
}

var errExportRollback = errors.New("could not restore export sidecar")

// Publish the ZIP last. A failed replacement restores the previous sidecars.
// Concurrent CLI exports may build in parallel but must retry a busy publication.
func publishArchive(stage, out string, sidecars []string) (err error) {
	unlock, err := lockArchivePublication(out)
	if err != nil {
		return fmt.Errorf("lock archive publication: %w", err)
	}
	defer unlock()
	staged := filepath.Join(stage, filepath.Base(out))
	for _, suffix := range sidecars {
		target, backup := out+suffix, staged+suffix+".old"
		info, statErr := os.Lstat(target)
		switch {
		case statErr == nil:
			if !info.Mode().IsRegular() {
				return fmt.Errorf("export sidecar is not a regular file: %s", target)
			}
			if err := os.Rename(target, backup); err != nil {
				return err
			}
			defer func() {
				if err != nil {
					if restoreErr := os.Rename(backup, target); restoreErr != nil {
						err = errors.Join(err, fmt.Errorf("%w from %s: %w", errExportRollback, backup, restoreErr))
					}
				}
			}()
		case os.IsNotExist(statErr):
			defer func() {
				if err != nil {
					if removeErr := os.Remove(target); removeErr != nil && !os.IsNotExist(removeErr) {
						err = errors.Join(err, removeErr)
					}
				}
			}()
		default:
			return statErr
		}
		if err := os.Rename(staged+suffix, target); err != nil {
			return err
		}
	}
	return os.Rename(staged, out)
}

func writeArchive(repo, path string, rels []string, manifest *BundleManifest) (string, error) {
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	archiveHash := sha256.New()
	archive := zip.NewWriter(io.MultiWriter(file, archiveHash))
	if manifest != nil {
		manifest.Files = make([]FileManifestEntry, len(rels))
	}
	// Small exports do not amortize the extra pass over compressed bytes.
	workers := min(8, runtime.GOMAXPROCS(0))
	if workers > 1 && len(rels) >= 128 {
		err = writeParallelEntries(repo, filepath.Dir(path), rels, manifest, archive, workers)
	} else {
		err = writeArchiveEntries(repo, rels, manifest, archive, 0, 1)
	}
	if err == nil {
		err = archive.Close()
	}
	if err := errors.Join(err, file.Close()); err != nil {
		return "", err
	}
	return hex.EncodeToString(archiveHash.Sum(nil)), nil
}

// Each worker streams its files into one temporary ZIP. Copy joins the already
// compressed entries in their original order, without buffering source files.
func writeParallelEntries(repo, stage string, rels []string, manifest *BundleManifest, archive *zip.Writer, workers int) error {
	partDir, err := os.MkdirTemp(stage, ".entries-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(partDir)
	parts := make([]*zip.ReadCloser, workers)
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for worker := range parts {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			partPath := filepath.Join(partDir, fmt.Sprintf("%d.zip", worker))
			file, err := os.Create(partPath)
			if err != nil {
				errs[worker] = err
				return
			}
			writer := zip.NewWriter(file)
			err = writeArchiveEntries(repo, rels, manifest, writer, worker, workers)
			if err = errors.Join(err, writer.Close(), file.Close()); err != nil {
				errs[worker] = err
				return
			}
			parts[worker], errs[worker] = zip.OpenReader(partPath)
		}(worker)
	}
	wg.Wait()
	for _, part := range parts {
		if part != nil {
			defer part.Close()
		}
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for index := range rels {
		if err := archive.Copy(parts[index%workers].File[index/workers]); err != nil {
			return err
		}
	}
	return nil
}

func writeArchiveEntries(repo string, rels []string, manifest *BundleManifest, archive *zip.Writer, first, stride int) error {
	var compressor *flate.Writer
	archive.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
		if compressor != nil {
			compressor.Reset(w)
			return compressor, nil
		}
		var err error
		compressor, err = flate.NewWriter(w, 4)
		return compressor, err
	})
	buf := make([]byte, 64*1024)
	for index := first; index < len(rels); index += stride {
		entry, err := addArchiveFile(archive, repo, rels[index], buf, manifest != nil)
		if err != nil {
			return fmt.Errorf("archive %s: %w", rels[index], err)
		}
		if manifest != nil {
			manifest.Files[index] = entry
		}
	}
	return nil
}

func addArchiveFile(archive *zip.Writer, repo, rel string, buf []byte, withHash bool) (_ FileManifestEntry, err error) {
	entry := FileManifestEntry{Path: rel}
	src, err := os.Open(platform.RepoPath(repo, rel))
	if err != nil {
		return entry, err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	info, err := src.Stat()
	if err != nil {
		return entry, err
	}
	if !info.Mode().IsRegular() {
		return entry, errors.New("not a regular file")
	}
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return entry, err
	}
	header.Name = rel
	header.Method = zip.Deflate
	dest, err := archive.CreateHeader(header)
	if err != nil {
		return entry, err
	}
	if !withHash {
		entry.Size, err = io.CopyBuffer(dest, src, buf)
		return entry, err
	}
	digest := sha256.New()
	entry.Size, err = io.CopyBuffer(dest, io.TeeReader(src, digest), buf)
	entry.SHA256 = hex.EncodeToString(digest.Sum(nil))
	return entry, err
}

func readConfigVersion(repo string) string {
	b, err := os.ReadFile(platform.RepoPath(repo, "config/codex-kit.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(b, &cfg) != nil {
		return ""
	}
	return cfg.Version
}

func resolveTokens(value, id, version string) string {
	value = strings.ReplaceAll(value, "${kitId}", id)
	value = strings.ReplaceAll(value, "${version}", version)
	return value
}
func errorsf(format string, args ...interface{}) error { return fmt.Errorf(format, args...) }
