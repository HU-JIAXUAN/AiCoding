package testengine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestNormalizeConfigAndRegistry(t *testing.T) {
	t.Parallel()
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileSmoke})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Timeout != 180*time.Second || cfg.LongTimeout != 600*time.Second || cfg.Concurrency != 1 {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
	if !filepath.IsAbs(cfg.Repo) || !filepath.IsAbs(cfg.Out) {
		t.Fatalf("config paths must be absolute: %#v", cfg)
	}

	seen := map[string]bool{}
	for _, testCase := range Registry(cfg) {
		if testCase.ID == "" || seen[testCase.ID] {
			t.Fatalf("registry contains empty or duplicate test id: %q", testCase.ID)
		}
		seen[testCase.ID] = true
	}
	for _, id := range []string{"ENV-001", "GO-001", "GO-005", "MOTOR-001", "MOTOR-002", "GIT-009", "EXP-002", "FRESH-001", "FRESH-003", "DOCS-006"} {
		if !seen[id] {
			t.Fatalf("registry is missing %s", id)
		}
	}
	for _, removed := range []string{"FULL-001", "REL-001", "FRESH-002"} {
		if seen[removed] {
			t.Fatalf("registry still contains recursive aggregate case %s", removed)
		}
	}

	for _, testCase := range Registry(cfg) {
		if strings.HasPrefix(testCase.ID, "MOTOR-") && (testCase.Severity != Required || !profileEnabled(testCase, ProfileFull) || profileEnabled(testCase, ProfileRelease) || profileEnabled(testCase, ProfileSmoke)) {
			t.Fatalf("motor host gates must run in Full: %+v", testCase)
		}
		if len(testCase.Command) < 2 || !strings.Contains(strings.ToLower(filepath.Base(testCase.Command[0])), "aicoding") {
			continue
		}
		subcommand := strings.ToLower(testCase.Command[1])
		if subcommand == "smoke" || subcommand == "ci" || subcommand == "full" {
			t.Fatalf("%s recursively calls compatibility aggregate: %s", testCase.ID, strings.Join(testCase.Command, " "))
		}
		if subcommand == "release" && len(testCase.Command) > 2 && strings.EqualFold(testCase.Command[2], "gate") {
			t.Fatalf("%s recursively calls release gate: %s", testCase.ID, strings.Join(testCase.Command, " "))
		}
	}

	if _, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: "nightly"}); err == nil {
		t.Fatal("invalid profile must fail")
	}
}

func TestCommandTimingBreakdownAndSlowestCases(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	cfg := Config{Repo: repo, Out: filepath.Join(repo, "results"), Profile: ProfileFull, Timeout: 10 * time.Second}
	result := runCommand(context.Background(), cfg, TestCase{
		ID: "TIMING-001", Category: "TEST", Title: "timed command", Severity: Required,
		Command: []string{"go", "version"},
	})
	if result.Status != Pass {
		t.Fatalf("timed command = %#v", result)
	}
	if result.QueueMS == nil || result.SetupMS == nil || result.ExecuteMS == nil || result.PersistMS == nil {
		t.Fatalf("timing fields are not all present: %#v", result)
	}
	if got := timingValue(result.QueueMS) + timingValue(result.SetupMS) + timingValue(result.ExecuteMS) + timingValue(result.PersistMS); got != result.DurationMS {
		t.Fatalf("timing sum = %d, duration = %d: %#v", got, result.DurationMS, result)
	}
	legacyJSON, err := json.Marshal(Result{ID: "SKIPPED", Status: Skip})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"queue_ms", "setup_ms", "execute_ms", "persist_ms"} {
		if bytes.Contains(legacyJSON, []byte(field)) {
			t.Fatalf("zero-value result must omit %s for compatibility: %s", field, legacyJSON)
		}
	}

	results := []Result{}
	for index := 1; index <= 6; index++ {
		results = append(results, Result{ID: fmt.Sprintf("CASE-%d", index), Status: Pass, DurationMS: int64(index)})
	}
	summary := summarize(cfg, time.Unix(0, 0), time.Unix(1, 0), results)
	if summary.CacheHitRatio == nil || *summary.CacheHitRatio != 0 {
		t.Fatalf("executed cache hit ratio = %#v", summary.CacheHitRatio)
	}
	if len(summary.SlowestCases) != 5 || summary.SlowestCases[0].ID != "CASE-6" || summary.SlowestCases[4].ID != "CASE-2" {
		t.Fatalf("slowest cases = %#v", summary.SlowestCases)
	}
}

func TestRegistryKeepsHermeticAndZipChecksInRelease(t *testing.T) {
	t.Parallel()
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileFull})
	if err != nil {
		t.Fatal(err)
	}
	full := map[string]TestCase{}
	release := map[string]TestCase{}
	for _, testCase := range Registry(cfg) {
		if profileEnabled(testCase, ProfileFull) {
			full[testCase.ID] = testCase
		}
		if profileEnabled(testCase, ProfileRelease) {
			release[testCase.ID] = testCase
		}
	}
	if _, exists := full["EXP-001"]; exists {
		t.Fatal("Full still contains Release ZIP")
	}
	if testCase := release["EXP-001"]; testCase.Kind != "release-zip" || testCase.Severity != Required {
		t.Fatalf("Release lost ZIP command: %#v", testCase)
	}
	if _, exists := full["FRESH-001"]; exists {
		t.Fatal("Full contains Release source verification")
	}
	if testCase := release["FRESH-001"]; testCase.Kind != "git-tree" || testCase.Severity != Required || len(testCase.Command) != 0 {
		t.Fatalf("Release source verification is not a private required leaf: %#v", testCase)
	}

	for _, id := range []string{"EXP-002", "FRESH-003"} {
		if testCase, exists := full[id]; !exists || testCase.Kind != "static" {
			t.Fatalf("Full lost static replacement %s: %#v", id, testCase)
		}
	}

}

func TestRegistryHasPrimitiveChecklistGate(t *testing.T) {
	t.Parallel()
	// todolist 0001: the registry must own the "new-primitive ADR carries a §12
	// self-review" gate as a static case in development profiles.
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileSmoke})
	if err != nil {
		t.Fatal(err)
	}
	for _, testCase := range Registry(cfg) {
		if testCase.ID != "ADR-001" {
			continue
		}
		if testCase.Kind != "static" || testCase.Severity != Required {
			t.Fatalf("ADR-001 must be a required static gate: %#v", testCase)
		}
		if len(testCase.Profiles) != len(developmentProfiles()) {
			t.Fatalf("ADR-001 must run in development profiles: %#v", testCase.Profiles)
		}
		return
	}
	t.Fatal("registry is missing the ADR-001 primitive-checklist gate")
}

func TestRegistryBuildCommandsAreBoundedAndBootstrapCoverageRemains(t *testing.T) {
	t.Parallel()
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileFull})
	if err != nil {
		t.Fatal(err)
	}
	buildCommands := 0
	goRunCommands := map[string]string{
		"GO-005": staticcheckCommand,
	}
	seenGoRun := map[string]bool{}
	found := map[string]TestCase{}
	for _, testCase := range Registry(cfg) {
		found[testCase.ID] = testCase
		if len(testCase.Command) == 0 || testCase.Command[0] != "go" {
			continue
		}
		if len(testCase.Command) > 1 && testCase.Command[1] == "build" {
			buildCommands++
		}
		if len(testCase.Command) > 1 && testCase.Command[1] == "run" {
			expected, ok := goRunCommands[testCase.ID]
			if !ok || len(testCase.Command) < 3 || testCase.Command[2] != expected {
				t.Fatalf("registry contains an unapproved or unpinned go run command: %#v", testCase)
			}
			seenGoRun[testCase.ID] = true
		}
	}
	if buildCommands > 1 {
		t.Fatalf("registry contains %d direct go build commands, want at most 1", buildCommands)
	}
	for id := range goRunCommands {
		if !seenGoRun[id] {
			t.Fatalf("registry is missing pinned go run command %s", id)
		}
	}
	if _, exists := found["BOOT-001"]; exists {
		t.Fatal("BOOT-001 duplicate build case is still registered")
	}
	if boot := found["BOOT-002"]; len(boot.Command) == 0 || !containsString(boot.Command, "--no-build") {
		t.Fatalf("BOOT-002 does not preserve the no-build CLI contract: %#v", boot)
	}
}

func TestFullGoTestAndStaticcheck(t *testing.T) {
	t.Parallel()
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileFull})
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]TestCase{}
	for _, testCase := range Registry(cfg) {
		found[testCase.ID] = testCase
	}
	staticcheck := found["GO-005"]
	if got := strings.Join(found["GO-001"].Command, " "); got != "go test ./..." {
		t.Fatalf("Full Go tests = %q", got)
	}
	if staticcheck.Severity != Required || strings.Join(staticcheck.Command, " ") != "go run "+staticcheckCommand+" ./..." {
		t.Fatalf("GO-005 policy mismatch: %#v", staticcheck)
	}
}

func TestDevelopmentProfilesAvoidRepeatedAndEnvironmentalGates(t *testing.T) {
	for _, profile := range []Profile{ProfileSmoke, ProfileFull, ProfileRelease} {
		selected := map[string]bool{}
		docSyncCommands := 0
		for _, testCase := range Registry(Config{Repo: t.TempDir(), Profile: profile}) {
			if testCase.ID == "HEALTH-001" || testCase.ID == "DOC-002" {
				t.Fatalf("obsolete duplicate/environment gate remains: %s", testCase.ID)
			}
			if !profileEnabled(testCase, profile) {
				continue
			}
			selected[testCase.ID] = true
			if len(testCase.Command) > 1 && testCase.Command[1] == "docsync" {
				docSyncCommands++
			}
		}
		if (profile == ProfileRelease && docSyncCommands != 0) || (profile != ProfileRelease && docSyncCommands != 1) {
			t.Fatalf("%s executes DocSync %d times", profile, docSyncCommands)
		}
		for _, id := range []string{"GO-001", "GO-005", "CSTYLE-007", "MOTOR-001", "MOTOR-002", "GIT-006"} {
			if selected[id] != (profile == ProfileFull) {
				t.Fatalf("%s selects %s=%v", profile, id, selected[id])
			}
		}
		for _, id := range []string{"BOOT-002", "SKILL-001", "LIFE-007", "GIT-008"} {
			if selected[id] != (profile != ProfileRelease) {
				t.Fatalf("%s selects %s=%v", profile, id, selected[id])
			}
		}
	}
}

func TestReleaseRunsSourceAndNotesBeforeExport(t *testing.T) {
	cfg := Config{Repo: t.TempDir(), Profile: ProfileRelease}
	var ids []string
	for _, tc := range Registry(cfg) {
		if profileEnabled(tc, cfg.Profile) {
			ids = append(ids, tc.ID)
		}
	}
	if got := strings.Join(ids, " "); got != "FRESH-001 GIT-004 EXP-001" {
		t.Fatalf("release cases in execution order: %s", got)
	}
}

func TestReleaseDoesNotExportWhenSourceOrNotesFail(t *testing.T) {
	for _, failed := range []string{"FRESH-001", "GIT-004"} {
		t.Run(failed, func(t *testing.T) {
			repo := newEngineEvidenceRepo(t)
			cfg := Config{
				Repo: repo, Out: t.TempDir(), Profile: ProfileRelease,
				Timeout: time.Minute, LongTimeout: time.Minute, releaseTreeOID: mustEngineGit(t, repo, "write-tree"),
			}
			var cases []TestCase
			for _, tc := range Registry(cfg) {
				if !profileEnabled(tc, cfg.Profile) {
					continue
				}
				// Make each prerequisite independently fail in front of the real exporter.
				if tc.ID != "EXP-001" {
					tc.Kind = "command"
					tc.Command = []string{"git", "rev-parse", "--is-inside-work-tree"}
					if tc.ID == failed {
						tc.Command = []string{"git", "rev-parse", "--verify", "refs/heads/missing"}
					}
				}
				cases = append(cases, tc)
			}
			results := runAll(context.Background(), cfg, cases)
			if len(results) != 3 {
				t.Fatalf("release results: %+v", results)
			}
			for _, result := range results[:2] {
				if (result.ID == failed && result.Status != Fail) || (result.ID != failed && result.Status != Pass) {
					t.Fatalf("expected %s to fail: %+v", failed, results)
				}
			}
			if last := results[2]; last.ID != "EXP-001" || last.Status != Skip || !strings.Contains(last.Reason, failed) {
				t.Fatalf("export did not report the failed prerequisite: %+v", last)
			}
			if _, err := os.Stat(filepath.Join(repo, "dist")); !os.IsNotExist(err) {
				t.Fatalf("unexpected release output directory: %v", err)
			}
		})
	}
}

func TestTaskfileEnsureBinUsesChecksumIncrementalBuild(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "Taskfile.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	start := strings.Index(text, "  ensure-bin:")
	if start < 0 {
		t.Fatal("Taskfile is missing ensure-bin")
	}
	ensureBin := text[start:]
	for _, required := range []string{
		"internal: true",
		"method: checksum",
		"'cmd/**/*.go'",
		"'internal/**/*.go'",
		"go.mod",
		"go.sum",
		"bin/aicoding.exe",
		"go build -o bin/aicoding.exe ./cmd/aicoding",
	} {
		if !strings.Contains(ensureBin, required) {
			t.Fatalf("ensure-bin is missing %q", required)
		}
	}
	if strings.Contains(ensureBin, "go run ./cmd/aicoding bootstrap") {
		t.Fatal("ensure-bin still compiles the CLI through go run")
	}
}

func TestCIPinsEffectiveGoVersionAndEveryActionBySHA(t *testing.T) {
	workflowPaths := []string{
		filepath.Join("..", "..", ".github", "workflows", "aicoding-ci.yml"),
		filepath.Join("..", "..", ".github", "workflows", "issue-governance.yml"),
	}
	pinnedUse := regexp.MustCompile(`^\s*-?\s*uses:\s+[^@\s]+@[0-9a-f]{40}\s+#\s+v[0-9]+\s*$`)
	for _, path := range workflowPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, "uses:") && !pinnedUse.MatchString(line) {
				t.Fatalf("workflow action is not pinned by full SHA with a major-version comment: %s", strings.TrimSpace(line))
			}
		}
	}
	data, err := os.ReadFile(workflowPaths[0])
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	if got := strings.Count(workflow, "go-version: '1.26.11'"); got != 1 {
		t.Fatalf("setup-go explicit go-version count = %d, want 1", got)
	}
	if strings.Contains(workflow, "go-version-file:") {
		t.Fatal("CI still uses go-version-file even though setup-go reads the go directive instead of the toolchain directive")
	}
	if got := strings.Count(workflow, "go version"); got != 1 {
		t.Fatalf("effective Go version log count = %d, want 1", got)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestRegistryTitlesPreserveReadableUTF8InJSON(t *testing.T) {
	t.Parallel()
	cfg, err := NormalizeConfig(Config{Repo: t.TempDir(), Profile: ProfileSmoke})
	if err != nil {
		t.Fatal(err)
	}
	testCases := Registry(cfg)
	if err := validateRegistryTitles(testCases); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"ENV-001": "仓库根目录识别",
		"ENV-005": "go.mod 模块路径",
	}
	results := make([]Result, 0, len(testCases))
	for _, testCase := range testCases {
		if !utf8.ValidString(testCase.Title) || strings.ContainsRune(testCase.Title, utf8.RuneError) {
			t.Fatalf("%s title is not readable UTF-8: %q", testCase.ID, testCase.Title)
		}
		results = append(results, Result{ID: testCase.ID, Title: testCase.Title})
	}

	encoded, err := json.Marshal(Report{Results: results})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Report
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, result := range decoded.Results {
		if expected, ok := want[result.ID]; ok && result.Title != expected {
			t.Fatalf("%s title = %q, want %q", result.ID, result.Title, expected)
		}
		delete(want, result.ID)
	}
	if len(want) != 0 {
		t.Fatalf("missing expected registry titles after JSON round trip: %#v", want)
	}
}

func TestValidateRegistryTitlesRejectsUnreadableText(t *testing.T) {
	for _, title := range []string{"Go \uFFFD汾", string([]byte{'G', 'o', ' ', 0xff})} {
		err := validateRegistryTitles([]TestCase{{ID: "ENV-002", Title: title}})
		if err == nil {
			t.Fatalf("validateRegistryTitles(%q) succeeded, want error", title)
		}
	}
}

func TestWriteLoadAndLatestDir(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	older := filepath.Join(repo, "test-results", "aicoding-global-test-20260101-000000")
	newer := filepath.Join(repo, "test-results", "aicoding-global-test-20260102-000000")
	for index, dir := range []string{older, newer} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		testReport := Report{
			Summary: Summary{Repo: repo, Profile: ProfileFull, Total: 1, Pass: 1, Conclusion: "PASS"},
			Results: []Result{{ID: "FIX-001", Status: Pass, Severity: Required, Profile: ProfileFull}},
		}
		if err := Write(dir, testReport); err != nil {
			t.Fatal(err)
		}
		stamp := time.Now().Add(time.Duration(index) * time.Second)
		if err := os.Chtimes(dir, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}

	latest, err := LatestDir(repo)
	if err != nil || latest != newer {
		t.Fatalf("LatestDir() = %q, %v; want %q", latest, err, newer)
	}
	loaded, err := Load(latest)
	if err != nil || loaded.Summary.Conclusion != "PASS" || len(loaded.Results) != 1 {
		t.Fatalf("unexpected loaded report: %#v, %v", loaded, err)
	}
}

func TestRunCanceledContextStillWritesFailureReport(t *testing.T) {
	t.Parallel()
	out := filepath.Join(t.TempDir(), "test-results", "aicoding-global-test-canceled")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	testReport, err := Run(ctx, Config{Repo: t.TempDir(), Out: out, Profile: ProfileSmoke})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run error = %v, want context.Canceled", err)
	}
	if testReport.Summary.Conclusion != "FAIL" || ExitCode(testReport, err) != 1 {
		t.Fatalf("unexpected canceled report: %#v", testReport)
	}
	if _, loadErr := Load(out); loadErr != nil {
		t.Fatalf("canceled run must persist its report: %v", loadErr)
	}
}

func TestSuccessfulTestResultRetentionKeepsLatestFive(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	for index := 0; index < 8; index++ {
		dir := filepath.Join(repo, "test-results", fmt.Sprintf("aicoding-global-test-20260721-1000%02d", index))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		testReport := Report{Summary: Summary{Conclusion: "PASS"}}
		if err := Write(dir, testReport); err != nil {
			t.Fatal(err)
		}
		stamp := time.Date(2026, 7, 21, 0, index, 0, 0, time.UTC)
		if err := os.Chtimes(filepath.Join(dir, "summary.json"), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	if err := retainSuccessfulTestResults(repo, Report{Summary: Summary{Conclusion: "PASS"}}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(repo, "test-results"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 5 {
		t.Fatalf("retained result count = %d, want 5", len(entries))
	}
	if _, err := os.Stat(filepath.Join(repo, "test-results", "aicoding-global-test-20260721-100007")); err != nil {
		t.Fatalf("latest result was removed: %v", err)
	}
}

func TestFailedRunDoesNotTriggerTestResultRetention(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	for index := 0; index < 8; index++ {
		dir := filepath.Join(repo, "test-results", fmt.Sprintf("aicoding-global-test-20260721-1000%02d", index))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := Write(dir, Report{Summary: Summary{Conclusion: "PASS"}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := retainSuccessfulTestResults(repo, Report{Summary: Summary{Conclusion: "FAIL", Fail: 1}}); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(repo, "test-results"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 8 {
		t.Fatalf("failed run triggered retention: retained %d, want 8", len(entries))
	}
}

func TestExecuteRejectsInvalidProfile(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := Execute([]string{"--profile", "nightly"}, &stdout, &stderr); code != 2 {
		t.Fatalf("Execute invalid profile exit code = %d, want 2", code)
	}
	if stderr.Len() == 0 || stdout.Len() != 0 {
		t.Fatalf("unexpected streams: stdout=%q stderr=%q", stdout.String(), stderr.String())
	}
}

func TestCLIAndCompatibilityToolUseSingleEngine(t *testing.T) {
	cliSource, err := os.ReadFile(filepath.Join("..", "cli", "test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"go run ./tools/aicoding-global-tester", "exec.CommandContext"} {
		if strings.Contains(string(cliSource), forbidden) {
			t.Fatalf("internal/cli/test.go still owns a second test runner: %q", forbidden)
		}
	}
	if !strings.Contains(string(cliSource), "testengine.Run") {
		t.Fatal("internal/cli/test.go does not route through testengine.Run")
	}

	toolSource, err := os.ReadFile(filepath.Join("..", "..", "tools", "aicoding-global-tester", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(toolSource), "testengine.Execute") {
		t.Fatal("compatibility tester tool does not route through testengine.Execute")
	}
}
