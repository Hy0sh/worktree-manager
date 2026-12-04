package worktree

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hy0sh/worktree-manager/internal/compose"
	"github.com/Hy0sh/worktree-manager/internal/stack"
)

// A .env.local or an IDE's local settings are git-ignored and each developer's
// own, and only the *.env files followed a worktree until `copy` named them.
func TestCreateCopiesTheFilesTheProjectLists(t *testing.T) {
	f := newFixture(t)
	mustWrite(t, filepath.Join(f.root, ".env.local"), "LOCAL=1")
	mustWrite(t, filepath.Join(f.root, "config", "dev.local.json"), "{}")
	mustWrite(t, filepath.Join(f.root, "config", "shared.json"), "{}")
	outside := filepath.Join(t.TempDir(), "secret.local.json")
	mustWrite(t, outside, "{}")
	if err := os.Symlink(outside, filepath.Join(f.root, "config", "leak.local.json")); err != nil {
		t.Fatal(err)
	}
	o := f.opts("feat/x")
	o.Project.Copy = []string{".env.local", "config/*.local.json"}
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	for _, rel := range []string{".env.local", "config/dev.local.json"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Errorf("%s should have been copied: %v", rel, err)
		}
	}
	secrets := t.TempDir()
	mustWrite(t, filepath.Join(secrets, "key.local.json"), "{}")
	if err := os.Symlink(secrets, filepath.Join(f.root, "linked")); err != nil {
		t.Fatal(err)
	}
	o.Project.Copy = append(o.Project.Copy, "linked/*.local.json")
	if err := os.RemoveAll(dest); err != nil {
		t.Fatal(err)
	}
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, rel := range []string{"config/shared.json", "config/leak.local.json", "linked/key.local.json"} {
		if _, err := os.Lstat(filepath.Join(dest, rel)); err == nil {
			t.Errorf("%s should not have been copied", rel)
		}
	}
}

// A tracked match is the branch's version of the file, never a stale copy.
func TestCreateKeepsTheBranchCopyOfATrackedMatch(t *testing.T) {
	f := newFixture(t)
	f.versioned = []string{"package.json"}
	f.tracked = map[string]string{"package.json": "from-the-branch"}
	mustWrite(t, filepath.Join(f.root, "package.json"), "from-the-main-repo")
	o := f.opts("feat/x")
	o.Project.Copy = []string{"*.json"}
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got := mustRead(t, filepath.Join(f.root, ".worktrees", "feat", "x", "package.json")); got != "from-the-branch" {
		t.Fatalf("package.json = %q, the branch's own must stay", got)
	}
}

// withInclude is a project that switched .worktreeinclude on and has the file,
// with the destination of a worktree to provision.
func withInclude(t *testing.T, f *fixture) (o Options, dest string, out *bytes.Buffer) {
	t.Helper()
	mustWrite(t, filepath.Join(f.root, ".worktreeinclude"), ".env.local\n")
	out = &bytes.Buffer{}
	o = f.opts("feat/x")
	o.Project.Worktreeinclude = true
	o.Out = out
	dest = filepath.Join(f.root, ".worktrees", "feat", "x")
	if err := os.MkdirAll(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	return o, dest, out
}

func gitWasAskedAbout(f *fixture, want string) bool { return lastCall(f, want) != "" }

func TestWorktreeincludeCopiesTheIgnoredFilesGitReports(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, ".env.local"), "LOCAL=1")
	mustWrite(t, filepath.Join(f.root, "cache", "a.bin"), "A")
	f.included = ".env.local\x00cache/a.bin\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	for rel, want := range map[string]string{".env.local": "LOCAL=1", "cache/a.bin": "A"} {
		if got := mustRead(t, filepath.Join(dest, rel)); got != want {
			t.Errorf("%s = %q, want %q", rel, got, want)
		}
	}
	// The main checkout's file, never the worktree's own copy of it.
	if call := lastCall(f, "--exclude-from"); !strings.Contains(call, "-C "+f.root+" ") || !strings.Contains(call, "--exclude-from=.worktreeinclude") {
		t.Errorf("git was asked %q, want the listing run in the main checkout", call)
	}
	if f.ignoreStdin != f.included {
		t.Errorf("check-ignore read %q, want the candidates", f.ignoreStdin)
	}
}

func TestWorktreeincludeAddsToCopy(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	o.Project.Copy = []string{"from-copy.local"}
	mustWrite(t, filepath.Join(f.root, "from-copy.local"), "1")
	mustWrite(t, filepath.Join(f.root, "from-include.local"), "2")
	f.included = "from-include.local\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	for _, rel := range []string{"from-copy.local", "from-include.local"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Errorf("%s should have been copied: %v", rel, err)
		}
	}
}

func TestWorktreeincludeOffDoesNothingButSaysSoOnCreate(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	o.Project.Worktreeinclude = false
	mustWrite(t, filepath.Join(f.root, ".env.local"), "1")
	f.included = ".env.local\x00"
	f.ignored = f.included

	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, ".env.local")); err == nil {
		t.Fatal("the setting is off: nothing may be copied")
	}
	if gitWasAskedAbout(f, "--exclude-from") || gitWasAskedAbout(f, "check-ignore") {
		t.Fatalf("the setting is off: git must not be asked, calls: %v", f.fake.Lines())
	}
	want := "wtm project edit myapp --worktreeinclude"
	if !strings.Contains(out.String(), want) {
		t.Fatalf("create should say how to enable it, got %q", out.String())
	}

	out.Reset()
	if err := provision(context.Background(), o, dest, keepWorktreeCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("start and adopt stay quiet, got %q", out.String())
	}

	// No file, nothing to mention.
	if err := os.Remove(filepath.Join(f.root, ".worktreeinclude")); err != nil {
		t.Fatal(err)
	}
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("no file, no note, got %q", out.String())
	}
}

func TestWorktreeincludeOnWithoutTheFileStaysSilent(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	if err := os.Remove(filepath.Join(f.root, ".worktreeinclude")); err != nil {
		t.Fatal(err)
	}
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 || gitWasAskedAbout(f, "--exclude-from") {
		t.Fatalf("no file: no output and no git call, got %q %v", out.String(), f.fake.Lines())
	}
}

func TestWorktreeincludeKeepsOnlyWhatGitAlsoIgnores(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, ".env.local"), "1")
	mustWrite(t, filepath.Join(f.root, "notignored.txt"), "2")
	f.included = ".env.local\x00notignored.txt\x00"
	f.ignored = ".env.local\x00"
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "notignored.txt")); err == nil {
		t.Fatal("a file git does not ignore must stay out")
	}
	if _, err := os.Stat(filepath.Join(dest, ".env.local")); err != nil {
		t.Fatalf(".env.local should have been copied: %v", err)
	}
}

func TestWorktreeincludeLeavesAPathTheBranchTracks(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	f.versioned = []string{"app.conf"}
	mustWrite(t, filepath.Join(f.root, "app.conf"), "main")
	f.included = "app.conf\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "app.conf")); err == nil || !strings.Contains(out.String(), "app.conf is tracked") {
		t.Fatalf("the branch's own path stays, with a warning; got %q", out.String())
	}
}

// git is asked once per provision, however many files the lists name.
func TestProvisionListsTheTrackedFilesOnce(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	o.Project.Copy = []string{"a.local", "b.local"}
	for _, name := range []string{"a.local", "b.local", "c.local", "d.local"} {
		mustWrite(t, filepath.Join(f.root, name), name)
	}
	f.included = "c.local\x00d.local\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	listings := 0
	for _, l := range f.fake.Lines() {
		if strings.Contains(l, "ls-files -z") && !strings.Contains(l, "--exclude-from") {
			listings++
		}
	}
	if listings != 1 {
		t.Fatalf("git listed the tracked files %d times, want 1", listings)
	}
}

// With git unable to say what the branch tracks, nothing that might be
// tracked is copied, and the failure is named once, not per file.
func TestCopyAndWorktreeincludeSkipEveryFileWhenGitCannotListTheTracked(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	o.Project.Copy = []string{"a.local", "b.local"}
	for _, name := range []string{"a.local", "b.local", "c.local"} {
		mustWrite(t, filepath.Join(f.root, name), name)
	}
	f.included = "c.local\x00"
	f.ignored = f.included
	f.lsFilesErr = true
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("a failing git must not fail the create: %v", err)
	}
	for _, name := range []string{"a.local", "b.local", "c.local"} {
		if _, err := os.Stat(filepath.Join(dest, name)); err == nil {
			t.Errorf("%s was copied although git could not say whether it is tracked", name)
		}
	}
	if n := strings.Count(out.String(), "git could not list what the branch tracks"); n != 1 {
		t.Fatalf("the failure should be named once, got %d times in %q", n, out.String())
	}
}

func TestStartDoesNotRepeatThatTheBranchTracksAnIncludedFile(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	f.versioned = []string{"app.conf"}
	mustWrite(t, filepath.Join(f.root, "app.conf"), "main")
	f.included = "app.conf\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, keepWorktreeCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if strings.Contains(out.String(), "tracked") {
		t.Fatalf("start should stay silent about it, got %q", out.String())
	}
}

// `copy` keeps naming a link to a directory: only .worktreeinclude, whose
// patterns match thousands of files, goes quiet about them.
func TestCopyPatternNamingALinkToADirectoryStillWarns(t *testing.T) {
	f := newFixture(t)
	var out bytes.Buffer
	o := f.opts("feat/x")
	o.Out = &out
	o.Project.Copy = []string{"config"}
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	mustWrite(t, filepath.Join(f.root, "real", "a.conf"), "A")
	if err := os.Symlink("real", filepath.Join(f.root, "config")); err != nil {
		t.Fatal(err)
	}
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if !strings.Contains(out.String(), "config") {
		t.Fatalf("a link to a directory in copy is named in a warning, got %q", out.String())
	}
}

func TestCopyFileStreamsTheContentAndKeepsTheMode(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	src := filepath.Join(root, "key.pem")
	body := strings.Repeat("0123456789abcdef", 1<<16)
	if err := os.WriteFile(src, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dest, "sub", "key.pem")
	if err := copyFile(src, dest, dst, overwriteCopies); err != nil {
		t.Fatalf("copyFile: %v", err)
	}
	info, err := os.Stat(dst)
	if err != nil || info.Mode().Perm() != 0o600 || mustRead(t, dst) != body {
		t.Fatalf("copy = %v %v, want the same content with mode 0600", info, err)
	}
}

func TestCopyPatternNamingADirectoryWarnsAndSkipsIt(t *testing.T) {
	f := newFixture(t)
	var out bytes.Buffer
	o := f.opts("feat/x")
	o.Out = &out
	o.Project.Copy = []string{"cache"}
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	mustWrite(t, filepath.Join(f.root, "cache", "a.bin"), "A")
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if !strings.Contains(out.String(), "cache is a directory") {
		t.Fatalf("a directory match is skipped with a warning, got %q", out.String())
	}
}

func TestWorktreeincludeStaysSilentOnALinkToADirectory(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, "node_modules", "pkg", "cli.js"), "x")
	if err := os.Symlink("pkg", filepath.Join(f.root, "node_modules", ".bin")); err != nil {
		t.Fatal(err)
	}
	f.included = "node_modules/.bin\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("a link to a directory is skipped without noise, got %q", out.String())
	}
	if _, err := os.Lstat(filepath.Join(dest, "node_modules", ".bin")); err == nil {
		t.Fatal("a link to a directory must not be copied")
	}
}

func TestWorktreeincludeOneUnreadableFileDoesNotStopTheRest(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode-000 file")
	}
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, "data", "a.txt"), "A")
	mustWrite(t, filepath.Join(f.root, "data", "b.txt"), "B")
	if err := os.Chmod(filepath.Join(f.root, "data", "a.txt"), 0); err != nil {
		t.Fatal(err)
	}
	f.included = "data/a.txt\x00data/b.txt\x00"
	f.ignored = f.included
	// A start repeats the pass, so it has to survive the same file.
	for _, mode := range []provisionMode{overwriteCopies, keepWorktreeCopies} {
		out.Reset()
		if err := provision(context.Background(), o, dest, mode); err != nil {
			t.Fatalf("an unreadable file must not fail provision: %v", err)
		}
		if !strings.Contains(out.String(), "warning: data/a.txt not copied") {
			t.Fatalf("the unreadable file is named in a warning, got %q", out.String())
		}
		if got := mustRead(t, filepath.Join(dest, "data", "b.txt")); got != "B" {
			t.Fatalf("b.txt = %q, the others are still copied", got)
		}
	}
}

func TestWorktreeincludeMatchingNothingIgnoredStaysSilent(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, "notignored.txt"), "1")
	f.included = "notignored.txt\x00"
	f.noneIgnored = true // check-ignore exits 1 when it ignores none of them
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("nothing ignored is not a failure, got %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(dest, "notignored.txt")); err == nil {
		t.Fatal("a file git does not ignore must stay out")
	}
	call := lastCall(f, "--exclude-from")
	if !strings.Contains(call, "--others --ignored") || strings.Contains(call, "--exclude-standard") {
		t.Fatalf("the listing must rely on .worktreeinclude alone, got %q", call)
	}
}

func TestWorktreeincludeReadsTheMainCheckoutsFile(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	if err := os.Remove(filepath.Join(f.root, ".worktreeinclude")); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(dest, ".worktreeinclude"), ".env.local\n")
	mustWrite(t, filepath.Join(f.root, ".env.local"), "1")
	f.included = ".env.local\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if out.Len() != 0 || gitWasAskedAbout(f, "--exclude-from") {
		t.Fatalf("the branch's own .worktreeinclude is never read, got %q %v", out.String(), f.fake.Lines())
	}
	if _, err := os.Stat(filepath.Join(dest, ".env.local")); err == nil {
		t.Fatal("nothing may be copied without the main checkout's file")
	}
}

func TestWorktreeincludeOnCreateOverwritesWhatTheWorktreeHolds(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, ".env.local"), "main")
	mustWrite(t, filepath.Join(dest, ".env.local"), "stale")
	f.included = ".env.local\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if got := mustRead(t, filepath.Join(dest, ".env.local")); got != "main" {
		t.Fatalf(".env.local = %q, create takes the main checkout as the reference", got)
	}
}

func TestWorktreeincludeRefusesWhatLeavesTheProject(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	outside := t.TempDir()
	mustWrite(t, filepath.Join(outside, "k.txt"), "secret")
	if err := os.Symlink(outside, filepath.Join(f.root, "linked")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "k.txt"), filepath.Join(f.root, "leak.txt")); err != nil {
		t.Fatal(err)
	}
	f.included = "../../outside.txt\x00linked/k.txt\x00leak.txt\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	for _, rel := range []string{"linked/k.txt", "leak.txt", "../../outside.txt"} {
		if _, err := os.Lstat(filepath.Join(dest, rel)); err == nil {
			t.Errorf("%s must not be copied", rel)
		}
	}
	for _, want := range []string{"must be a relative path", "behind a symlink", "links outside the project"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestWorktreeincludeOnStartKeepsAnEditAndRestoresAGap(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, "a.local"), "main")
	mustWrite(t, filepath.Join(f.root, "b.local"), "main")
	mustWrite(t, filepath.Join(dest, "a.local"), "edited")
	f.included = "a.local\x00b.local\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, keepWorktreeCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if got := mustRead(t, filepath.Join(dest, "a.local")); got != "edited" {
		t.Errorf("a.local = %q, the worktree's edit must stay", got)
	}
	if got := mustRead(t, filepath.Join(dest, "b.local")); got != "main" {
		t.Errorf("b.local = %q, a missing file comes back", got)
	}
	if call := lastCall(f, "-- a.local"); call != "" {
		t.Errorf("a file the worktree holds needs no git call, got %q", call)
	}
}

func TestWorktreeincludeGitFailureDoesNotStopTheRest(t *testing.T) {
	f := newFixture(t)
	o, dest, out := withInclude(t, f)
	o.Project.Copy = []string{".env.local"}
	mustWrite(t, filepath.Join(f.root, ".env.local"), "1")
	f.includeErr = true
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("git failing must not fail the create: %v", err)
	}
	if !strings.Contains(out.String(), "not applied") {
		t.Fatalf("the failure is a warning, got %q", out.String())
	}
	if _, err := os.Stat(filepath.Join(dest, ".env.local")); err != nil {
		t.Fatalf("copy still applies: %v", err)
	}
}

func TestWorktreeincludeUnstattableFileIsOneWarning(t *testing.T) {
	f := newFixture(t)
	o, _, out := withInclude(t, f)
	// A regular file as the project directory makes the Stat fail with
	// ENOTDIR, which is not "does not exist".
	notADir := filepath.Join(t.TempDir(), "file")
	mustWrite(t, notADir, "x")
	o.Project.Dir = notADir
	if err := copyIncluded(context.Background(), o, t.TempDir(), overwriteCopies, nil); err != nil {
		t.Fatalf("an unreadable file must not fail the create: %v", err)
	}
	if got := strings.Count(out.String(), "not applied"); got != 1 {
		t.Fatalf("want one warning, got %d in %q", got, out.String())
	}
}

func TestWorktreeincludeReadsNamesWithSpacesAndNewlinesWhole(t *testing.T) {
	f := newFixture(t)
	o, dest, _ := withInclude(t, f)
	mustWrite(t, filepath.Join(f.root, "my file.txt"), "1")
	mustWrite(t, filepath.Join(f.root, "a\nb.txt"), "2")
	f.included = "my file.txt\x00a\nb.txt\x00"
	f.ignored = f.included
	if err := provision(context.Background(), o, dest, overwriteCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	for _, rel := range []string{"my file.txt", "a\nb.txt"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Errorf("%q should have been copied: %v", rel, err)
		}
	}
}

// A start keeps the worktree's own compose override, but the one wtm generated
// is no edit of anyone's, and the project's own replaces it once it exists.
func TestStartReplacesTheGeneratedOverrideWithTheProjectOne(t *testing.T) {
	f := newFixture(t)
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	mustWrite(t, filepath.Join(dest, "compose.override.yaml"), generatedHeader+"\nname: x\n")
	mustWrite(t, filepath.Join(f.root, "compose.override.yaml"), "services: {}\n")
	if err := provision(context.Background(), f.opts("feat/x"), dest, keepWorktreeCopies); err != nil {
		t.Fatalf("provision: %v", err)
	}
	if got := mustRead(t, filepath.Join(dest, "compose.override.yaml")); got != "services: {}\n" {
		t.Fatalf("compose.override.yaml = %q, want the project's own", got)
	}
}

func TestCreateCopiesEnvFilesAndComposeOverride(t *testing.T) {
	f := newFixture(t)
	mustWrite(t, filepath.Join(f.root, ".env"), "ROOT=1")
	mustWrite(t, filepath.Join(f.root, "backend", "app.env"), "APP=1")
	mustWrite(t, filepath.Join(f.root, "a", "b", "deep.env"), "DEEP=1")
	mustWrite(t, filepath.Join(f.root, "a", "b", "c", "toodeep.env"), "TOO=1")
	mustWrite(t, filepath.Join(f.root, "node_modules", "skipped.env"), "NO=1")
	mustWrite(t, filepath.Join(f.root, "compose.override.yaml"), "services: {}")

	o := f.opts("feat/x")
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}

	dest := filepath.Join(f.root, ".worktrees", "feat/x")
	for _, rel := range []string{".env", "backend/app.env", "a/b/deep.env", "compose.override.yaml"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Fatalf("%s should have been copied: %v", rel, err)
		}
	}
	for _, rel := range []string{"a/b/c/toodeep.env", "node_modules/skipped.env"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s should not have been copied", rel)
		}
	}
}

// forceSymlink replaces symlinks and the empty directory trees Docker
// materialises at missing bind-mount sources, and nothing else: a path
// holding real content is a conflict to surface, never something to delete.
func TestForceSymlinkRefusesRealContent(t *testing.T) {
	target := t.TempDir()

	dir := t.TempDir()
	link := filepath.Join(dir, ".db-snapshot")
	mustWrite(t, filepath.Join(link, "precious.sql"), "data")
	if err := forceSymlink(target, link); err == nil || !strings.Contains(err.Error(), link) {
		t.Fatalf("a directory with real files must be refused naming the path, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(link, "precious.sql")); err != nil {
		t.Fatalf("the refused content must be intact: %v", err)
	}

	file := filepath.Join(t.TempDir(), ".git-container")
	mustWrite(t, file, "tracked")
	if err := forceSymlink(target, file); err == nil {
		t.Fatal("a regular file must be refused")
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != "tracked" {
		t.Fatalf("the refused file must be intact: %q, %v", got, err)
	}
}

func TestForceSymlinkToleratesFinderNoise(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, ".db-snapshot")
	if err := os.MkdirAll(link, 0o755); err != nil {
		t.Fatal(err)
	}
	// Docker materialised the directory, then Finder dropped its metadata.
	if err := os.WriteFile(filepath.Join(link, ".DS_Store"), []byte{0}, 0o644); err != nil {
		t.Fatal(err)
	}
	target := t.TempDir()
	if err := forceSymlink(target, link); err != nil {
		t.Fatalf("a .DS_Store must not block the link: %v", err)
	}
	if got, _ := os.Readlink(link); got != target {
		t.Fatalf("link points at %q", got)
	}
}

func TestForceSymlinkNamesTheOffendingFile(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, ".db-snapshot")
	if err := os.MkdirAll(link, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(link, "data.sql"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := forceSymlink(t.TempDir(), link)
	if err == nil || !strings.Contains(err.Error(), "data.sql") {
		t.Fatalf("the error should name the file to move, got %v", err)
	}
}

// A checkout can lay a symlink down where a copy lands (a branch tracking .env
// as a link, even one escaping the worktree): writing through it would put the
// developer's env values at a path the branch chose, so the copy replaces it.
func TestCopyEnvFilesNeverWritesThroughADestinationSymlink(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	mustWrite(t, filepath.Join(root, ".env"), "SECRET=1")
	outside := filepath.Join(filepath.Dir(dest), "pillaged.txt")
	if err := os.Symlink(outside, filepath.Join(dest, ".env")); err != nil {
		t.Fatal(err)
	}

	if err := copyEnvFiles(root, dest, overwriteCopies, t.Logf); err != nil {
		t.Fatalf("copyEnvFiles: %v", err)
	}
	info, err := os.Lstat(filepath.Join(dest, ".env"))
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf(".env must be the worktree's own regular file, got %v, %v", info, err)
	}
	got, err := os.ReadFile(filepath.Join(dest, ".env"))
	if err != nil || string(got) != "SECRET=1" {
		t.Fatalf(".env = %q, %v", got, err)
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Fatalf("nothing may be written where the link pointed: %s exists", outside)
	}
}

// A dangling .env symlink in the project (.env -> .env.local before that file
// exists) is the developer's state, not a reason to fail the whole create.
func TestCopyEnvFilesSkipsADanglingSourceSymlink(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	if err := os.Symlink(".env.local", filepath.Join(root, ".env")); err != nil {
		t.Fatal(err)
	}
	mustWrite(t, filepath.Join(root, "backend", "app.env"), "APP=1")

	var warned bool
	logf := func(format string, args ...any) { warned = true }
	if err := copyEnvFiles(root, dest, overwriteCopies, logf); err != nil {
		t.Fatalf("a dangling symlink must be skipped, not fail the copy: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "backend", "app.env")); err != nil {
		t.Fatalf("the other env files must still be copied: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, ".env")); !os.IsNotExist(err) {
		t.Fatal("the dangling link itself must not be copied")
	}
	if !warned {
		t.Fatal("the skip must be said, silence would hide a missing env")
	}
}

// A repository can hold a symlink pointing anywhere on disk (e.g. checked out
// from a hostile branch); following it into a copy would pull that target's
// content into the worktree. Only a target inside the project may be copied.
func TestCopyEnvFilesSkipsASymlinkLeavingTheProject(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	secret := filepath.Join(t.TempDir(), "id_rsa")
	if err := os.WriteFile(secret, []byte("PRIVATE KEY"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, "config.env")); err != nil {
		t.Fatal(err)
	}
	var warned []string
	logf := func(format string, args ...any) { warned = append(warned, fmt.Sprintf(format, args...)) }
	if err := copyEnvFiles(root, dest, overwriteCopies, logf); err != nil {
		t.Fatalf("a hostile link must be skipped, not fail the create: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "config.env")); !os.IsNotExist(err) {
		t.Fatal("the out-of-project target was copied")
	}
	if len(warned) == 0 || !strings.Contains(warned[0], "outside the project") {
		t.Fatalf("expected a warning, got %v", warned)
	}
}

// The compose override is copied like the .env files, and gets their rule.
func TestComposeOverrideLinkLeavingTheProjectIsNotCopied(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	secret := filepath.Join(t.TempDir(), "credentials")
	if err := os.WriteFile(secret, []byte("aws_secret_access_key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(root, compose.OverrideNames[0])); err != nil {
		t.Fatal(err)
	}
	if err := copyComposeOverrides(root, dest, overwriteCopies, func(string, ...any) {}); err != nil {
		t.Fatalf("a hostile link must be skipped, not fail the create: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, compose.OverrideNames[0])); !os.IsNotExist(err) {
		t.Fatal("the out-of-project target was copied")
	}
}

// A project publishing no port writes no ports file, so one standing there is
// the branch's: committed as a link, it had a host file spliced into compose.
func TestAPortsFileNotWrittenByWtmIsRemoved(t *testing.T) {
	f := newFixture(t)
	mustWrite(t, filepath.Join(f.root, "compose.yaml"), "services:\n  worker:\n    image: busybox\n")
	dest := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "id_rsa"), filepath.Join(dest, portsOverride)); err != nil {
		t.Fatal(err)
	}
	if err := allocatePorts(context.Background(), f.opts("feat/x"), stack.Worktree{Index: 1}, dest); err != nil {
		t.Fatalf("allocatePorts: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(dest, portsOverride)); !os.IsNotExist(err) {
		t.Fatal("the planted ports file must go")
	}
}

func TestCopyEnvFilesStillFollowsALinkInsideTheProject(t *testing.T) {
	// .env -> .env.local is the developer state the follow exists for.
	root, dest := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".env.local"), []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, ".env.local"), filepath.Join(root, ".env")); err != nil {
		t.Fatal(err)
	}
	if err := copyEnvFiles(root, dest, overwriteCopies, func(string, ...any) {}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dest, ".env")); string(data) != "A=1\n" {
		t.Fatalf(".env should hold the snapshot of the linked values, got %q", data)
	}
}

func TestCopyEnvFilesSkipsALinkToADirectory(t *testing.T) {
	root, dest := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "envs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "envs"), filepath.Join(root, ".env")); err != nil {
		t.Fatal(err)
	}
	if err := copyEnvFiles(root, dest, overwriteCopies, func(string, ...any) {}); err != nil {
		t.Fatalf("a directory target must be skipped, not fail the create: %v", err)
	}
}

// Every override name compose.Files detects must be copied: the start command
// passes each detected name to docker compose -f against the worktree, so a
// detected-but-not-copied override makes the stack fail on a missing file.
func TestCreateCopiesEveryComposeOverrideName(t *testing.T) {
	for _, name := range []string{
		"compose.override.yaml", "compose.override.yml",
		"docker-compose.override.yaml", "docker-compose.override.yml",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			mustWrite(t, filepath.Join(f.root, name), "services: {}")

			o := f.opts("feat/x")
			o.NoStart = true
			if err := Create(context.Background(), o); err != nil {
				t.Fatalf("Create: %v", err)
			}
			dest := filepath.Join(f.root, ".worktrees", "feat/x")
			if _, err := os.Stat(filepath.Join(dest, name)); err != nil {
				t.Fatalf("%s should have been copied: %v", name, err)
			}
		})
	}
}

// .git-container is a macOS/VirtioFS workaround a project opts into, not
// something every repository should be littered with.
func TestCreateSkipsGitContainerByDefault(t *testing.T) {
	f := newFixture(t)
	o := f.opts("feat/x")
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	for _, p := range []string{
		filepath.Join(f.root, ".worktrees", "feat", "x", ".git-container"),
		filepath.Join(f.root, ".git-container"),
	} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("%s should not be created unless the project asks for it", p)
		}
	}
}

func TestCreateLinksGitContainerOnBothSides(t *testing.T) {
	f := newFixture(t)
	o := f.opts("feat/x")
	o.NoStart = true
	o.Project.GitContainer = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	dest := filepath.Join(f.root, ".worktrees", "feat/x")
	for _, p := range []string{filepath.Join(dest, ".git-container"), filepath.Join(f.root, ".git-container")} {
		target, err := os.Readlink(p)
		if err != nil {
			t.Fatalf("%s should be a symlink: %v", p, err)
		}
		if target == "" {
			t.Fatalf("%s points nowhere", p)
		}
	}
}

func TestCreateLinksDbSnapshotDirectoryWhenDumpEnabled(t *testing.T) {
	f := newFixture(t)
	o := f.opts("feat/x")
	o.NoStart = true
	o.Project.Dump = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	link := filepath.Join(f.root, ".worktrees", "feat/x", ".db-snapshot")
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatalf(".db-snapshot should be a symlink: %v", err)
	}
	want := filepath.Join(f.backups, "myapp")
	if target != want {
		t.Fatalf("symlink target = %q, want %q (a directory, not a file)", target, want)
	}
	info, err := os.Stat(link)
	if err != nil || !info.IsDir() {
		t.Fatalf("the symlink must resolve to an existing directory: %v", err)
	}
}

func TestCreateWithoutDumpLeavesNoSnapshotLink(t *testing.T) {
	f := newFixture(t)
	o := f.opts("feat/x")
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	link := filepath.Join(f.root, ".worktrees", "feat/x", ".db-snapshot")
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal(".db-snapshot should not exist when dump is disabled")
	}
}

// The copies and links belong to the stack, not to the checkout. A worktree
// that lost them, created before they existed or cleaned up by hand, has to
// get them back on start instead of failing inside docker.
func TestStartRestoresTheMissingProvisionedArtifacts(t *testing.T) {
	f := newFixture(t)
	mustWrite(t, filepath.Join(f.root, ".env"), "ROOT=1")
	mustWrite(t, filepath.Join(f.root, "compose.override.yaml"), "services: {}")
	o := f.opts("feat/x")
	o.NoStart = true
	o.Project.Dump = true
	o.Project.GitContainer = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	for _, rel := range []string{".env", "compose.override.yaml", ".git-container", ".db-snapshot"} {
		if err := os.RemoveAll(filepath.Join(dest, rel)); err != nil {
			t.Fatal(err)
		}
	}

	start := f.opts("feat/x")
	start.Project.Dump = true
	start.Project.GitContainer = true
	if err := Start(context.Background(), start); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, rel := range []string{".env", "compose.override.yaml"} {
		if _, err := os.Stat(filepath.Join(dest, rel)); err != nil {
			t.Fatalf("%s should have been copied again: %v", rel, err)
		}
	}
	for _, rel := range []string{".git-container", ".db-snapshot"} {
		if _, err := os.Readlink(filepath.Join(dest, rel)); err != nil {
			t.Fatalf("%s should be a symlink again: %v", rel, err)
		}
	}
}

// A .env tracked by git is already in the fresh checkout, and create still
// takes the main repository's copy as the reference, which is what carries the
// developer's local values. Only start defers to what the worktree holds.
func TestCreateOverwritesAnEnvFileTheCheckoutAlreadyCarries(t *testing.T) {
	f := newFixture(t)
	f.tracked = map[string]string{".env": "ROOT=from-the-branch"}
	mustWrite(t, filepath.Join(f.root, ".env"), "ROOT=from-the-main-repo")
	o := f.opts("feat/x")
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(f.root, ".worktrees", "feat", "x", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "ROOT=from-the-main-repo") {
		t.Fatalf(".env = %q, create should have carried the main repository's copy over", got)
	}
}

// start fills the gaps and stops there: an env file adjusted for the task at
// hand is the worktree's own state, not a stale copy to refresh.
func TestStartKeepsAnEnvFileEditedInTheWorktree(t *testing.T) {
	f := newFixture(t)
	mustWrite(t, filepath.Join(f.root, ".env"), "ROOT=1")
	o := f.opts("feat/x")
	o.NoStart = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	dest := filepath.Join(f.root, ".worktrees", "feat", "x")
	mustWrite(t, filepath.Join(dest, ".env"), "ROOT=edited")

	if err := Start(context.Background(), f.opts("feat/x")); err != nil {
		t.Fatalf("Start: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, ".env"))
	if err != nil {
		t.Fatal(err)
	}
	// The edit survives, and the port block start writes lands beside it rather
	// than over it: that is what the marked section is for.
	if !strings.HasPrefix(string(got), "ROOT=edited") {
		t.Fatalf(".env = %q, start overwrote a worktree edit", got)
	}
	if !strings.Contains(string(got), "BACKEND_PORT=") {
		t.Fatalf(".env = %q, start should have written the ports it allocated", got)
	}
}

// Docker materialises a directory at the source of a bind-mount that does not
// exist, so what start has to replace by the link can be a non-empty directory.
func TestStartReplacesTheDirectoryDockerLeftInsteadOfTheSnapshotLink(t *testing.T) {
	f := newFixture(t)
	o := f.opts("feat/x")
	o.NoStart = true
	o.Project.Dump = true
	if err := Create(context.Background(), o); err != nil {
		t.Fatalf("Create: %v", err)
	}
	link := filepath.Join(f.root, ".worktrees", "feat", "x", ".db-snapshot")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(link, "restore-snapshot.sh"), 0o755); err != nil {
		t.Fatal(err)
	}

	start := f.opts("feat/x")
	start.Project.Dump = true
	if err := Start(context.Background(), start); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if _, err := os.Readlink(link); err != nil {
		t.Fatalf(".db-snapshot should be a symlink again: %v", err)
	}
}

func TestCopyFileKeepModeReplacesASymlink(t *testing.T) {
	// A worktree provisioned by wtm <= 0.4.1 can hold .env as a symlink; the
	// keep mode must not preserve it, only a regular file is worth keeping.
	root, dest := t.TempDir(), t.TempDir()
	src := filepath.Join(root, ".env")
	if err := os.WriteFile(src, []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(dest, ".env")
	if err := os.Symlink(victim, dst); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(src, dest, dst, keepWorktreeCopies); err != nil {
		t.Fatalf("copyFile: %v", err)
	}
	if data, _ := os.ReadFile(victim); string(data) != "precious" {
		t.Fatalf("victim was written through: %q", data)
	}
	if info, _ := os.Lstat(dst); info.Mode()&os.ModeSymlink != 0 {
		t.Fatal(".env should now be a regular copy")
	}
}

func TestCopyEnvFilesRefusesAnIntermediateSymlinkEscape(t *testing.T) {
	root, dest, outside := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "backend"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "backend", "app.env"), []byte("A=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dest, "backend")); err != nil {
		t.Fatal(err)
	}
	err := copyEnvFiles(root, dest, overwriteCopies, func(string, ...any) {})
	if err == nil {
		t.Fatal("expected an error")
	}
	if _, statErr := os.Stat(filepath.Join(outside, "app.env")); !os.IsNotExist(statErr) {
		t.Fatal("env values landed outside the worktree")
	}
}

func TestWriteSnapshotOverrideReplacesASymlink(t *testing.T) {
	dest := t.TempDir()
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("precious"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, filepath.Join(dest, snapshotOverride)); err != nil {
		t.Fatal(err)
	}
	if err := writeSnapshotOverride(dest, "db"); err != nil {
		t.Fatalf("writeSnapshotOverride: %v", err)
	}
	if data, _ := os.ReadFile(victim); string(data) != "precious" {
		t.Fatalf("victim overwritten: %q", data)
	}
}
