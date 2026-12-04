package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Hy0sh/worktree-manager/internal/config"
	"github.com/Hy0sh/worktree-manager/internal/execx"
	"github.com/Hy0sh/worktree-manager/internal/stack"
)

// git runs a git command in the project repository, which always exists where
// a worktree's own directory may not.
func (o Options) git(ctx context.Context, args ...string) (execx.Result, error) {
	return o.Runner.Run(ctx, execx.Cmd{
		Name: "git",
		Args: append([]string{"-C", o.Project.Dir}, args...),
	})
}

// pruneEmptyParents drops the directories a slashed branch name created
// (.worktrees/feat for feat/x), which git leaves behind empty. It stops at the
// first non-empty directory and never touches root itself.
func pruneEmptyParents(path, root string) {
	for dir := filepath.Dir(path); strings.HasPrefix(dir, root+string(os.PathSeparator)); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil {
			return
		}
	}
}

// trackedChanges reports uncommitted changes to tracked files, ignoring the
// untracked artifacts wtm itself put there.
func trackedChanges(ctx context.Context, o Options, wtPath string) (string, error) {
	res, err := o.Runner.Run(ctx, execx.Cmd{
		Name: "git",
		Args: []string{"-C", wtPath, "status", "--porcelain", "--untracked-files=no"},
	})
	if err != nil {
		return "", fmt.Errorf("worktree status: %w", err)
	}
	return strings.TrimSpace(res.Stdout), nil
}

// addWorktree checks the branch out into dest: an existing local branch is
// reused, a branch that only exists on a remote is checked out tracking it, and
// an unknown branch is cut from base.
func addWorktree(ctx context.Context, o Options, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", filepath.Dir(dest), err)
	}
	flags, ref, err := startPoint(ctx, o, "-b")
	if err != nil {
		return err
	}
	args := append(append([]string{"-C", o.Project.Dir, "worktree", "add"}, flags...), dest, ref)
	if _, err := o.Runner.Run(ctx, execx.Cmd{Name: "git", Args: args, Live: true}); err != nil {
		return fmt.Errorf("creating the worktree: %w", err)
	}
	return nil
}

// startPoint is where o.Branch comes from, as the flags and the ref git takes:
// a local branch as-is, one only a remote carries tracked, any other cut from
// base. create is the command's flag for a new branch, -b or -c.
func startPoint(ctx context.Context, o Options, create string) (flags []string, ref string, err error) {
	if branchExists(ctx, o) {
		o.logf("branch %s already exists locally: checked out as-is, base %q ignored", o.Branch, o.Base)
		return nil, o.Branch, nil
	}
	remote, err := remoteBranch(ctx, o)
	if err != nil {
		return nil, "", err
	}
	if remote == "" {
		noteBaseBehind(ctx, o)
		return []string{create, o.Branch}, o.Base, nil
	}
	o.logf("branch %s only exists on %s: checked out from %s/%s with its upstream set, base %q ignored",
		o.Branch, remote, remote, o.Branch, o.Base)
	return []string{"--track", create, o.Branch}, remote + "/" + o.Branch, nil
}

// refuseBadBranch stops a branch git would read as an option or a refspec, and
// a base it would read as an option, before anything runs.
func refuseBadBranch(o Options) error {
	if err := refuseOptionLike(o.Branch, o.Base); err != nil {
		return err
	}
	return refuseRefspec(o.Branch)
}

// noteBaseBehind says when the local base the worktree is cut from trails its
// remote; nothing else refreshes it. The cut does not move: someone holding
// unpushed commits on the base would silently get a worktree without them.
func noteBaseBehind(ctx context.Context, o Options) {
	for _, r := range remotes(ctx, o) {
		if !refExists(ctx, o, "refs/remotes/"+r+"/"+o.Base) {
			continue
		}
		// Only the first remote carrying the base is asked. A base living on
		// two remotes is a repository wtm has no business picking sides in.
		_, _ = o.git(ctx, "fetch", "--quiet", r, o.Base)
		res, err := o.git(ctx, "rev-list", "--count", o.Base+".."+r+"/"+o.Base)
		// Offline, behind a VPN, or a base that only exists on the remote: no
		// count, so no gap to claim. A create is not where a network problem
		// gets reported.
		if err != nil {
			return
		}
		if n := strings.TrimSpace(res.Stdout); n != "" && n != "0" {
			o.logf("note: %s is %s commit(s) behind %s/%s, this worktree starts from the local ref",
				o.Base, n, r, o.Base)
		}
		return
	}
}

// remoteBranch returns the single remote that carries o.Branch, or "" when none
// does. Without it, a branch living only on a remote gets cut from base: same
// name, none of its commits, no upstream, a divergence at the first push.
func remoteBranch(ctx context.Context, o Options) (string, error) {
	all := remotes(ctx, o)
	carriers := trackingRefs(ctx, o, all)
	if len(carriers) == 0 {
		// The branch may have been pushed since the last fetch, and only the
		// tracking ref can tell. A branch that exists nowhere makes this fail,
		// which is the ordinary case of creating one, hence the silence.
		for _, r := range all {
			_, _ = o.git(ctx, "fetch", "--quiet", r, o.Branch)
		}
		carriers = trackingRefs(ctx, o, all)
	}
	switch len(carriers) {
	case 0:
		return "", nil
	case 1:
		return carriers[0], nil
	default:
		// This is git's own rule for the same situation: guessing which remote
		// was meant is worse than asking.
		return "", fmt.Errorf("branch %s exists on several remotes (%s): pick one yourself with "+
			"`git branch %s <remote>/%s`, then rerun",
			o.Branch, strings.Join(carriers, ", "), o.Branch, o.Branch)
	}
}

func trackingRefs(ctx context.Context, o Options, all []string) []string {
	var carriers []string
	for _, r := range all {
		if refExists(ctx, o, "refs/remotes/"+r+"/"+o.Branch) {
			carriers = append(carriers, r)
		}
	}
	return carriers
}

func remotes(ctx context.Context, o Options) []string {
	res, err := o.git(ctx, "remote")
	if err != nil {
		return nil
	}
	return strings.Fields(res.Stdout)
}

func branchExists(ctx context.Context, o Options) bool {
	return refExists(ctx, o, "refs/heads/"+o.Branch)
}

func refExists(ctx context.Context, o Options, ref string) bool {
	_, err := o.git(ctx, "rev-parse", "--verify", "--quiet", ref)
	return err == nil
}

// includedIgnored lists the untracked files .worktreeinclude matches that git
// also ignores. The listing uses .worktreeinclude alone (no --exclude-standard),
// then check-ignore keeps what the repo's ignore rules ignore; candidates go in via stdin.
func includedIgnored(ctx context.Context, o Options) ([]string, error) {
	root := o.Project.Dir
	listed, err := o.Runner.Run(ctx, execx.Cmd{
		Name: "git",
		Args: []string{"-C", root, "ls-files", "-z", "--others", "--ignored", "--exclude-from=" + config.WorktreeincludeFile},
	})
	if err != nil {
		return nil, fmt.Errorf("listing the files %s matches: %w", config.WorktreeincludeFile, err)
	}
	if listed.Stdout == "" {
		return nil, nil
	}
	confirmed, err := o.Runner.Run(ctx, execx.Cmd{
		Name:  "git",
		Args:  []string{"-C", root, "check-ignore", "-z", "--stdin"},
		Stdin: strings.NewReader(listed.Stdout),
	})
	if err != nil {
		// check-ignore exits 1 when none of the paths is ignored.
		var cmdErr *execx.Error
		if errors.As(err, &cmdErr) && cmdErr.ExitCode == 1 {
			return nil, nil
		}
		return nil, fmt.Errorf("checking which of them git ignores: %w", err)
	}
	var paths []string
	for _, p := range strings.Split(confirmed.Stdout, "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths, nil
}

// listTracked returns the paths git follows in dir, slash-separated. One
// listing answers for every file: a spawn per file is minutes on node_modules/.
// Names are matched as plain strings, so [ab].txt is no glob and -x no option.
func listTracked(ctx context.Context, o Options, dir string) (map[string]bool, error) {
	res, err := o.Runner.Run(ctx, execx.Cmd{
		Name: "git",
		Args: []string{"-C", dir, "ls-files", "-z"},
	})
	if err != nil {
		return nil, err
	}
	files := map[string]bool{}
	for _, p := range strings.Split(res.Stdout, "\x00") {
		if p != "" {
			files[p] = true
		}
	}
	return files, nil
}

// trackedFiles lists what git follows in a checkout the first time it is asked,
// and says a failure once however many files it then refuses.
type trackedFiles struct {
	ctx    context.Context
	o      Options
	dir    string
	loaded bool
	files  map[string]bool
	err    error
	warned bool
}

func (t *trackedFiles) has(rel string) (bool, error) {
	if !t.loaded {
		t.files, t.err = listTracked(t.ctx, t.o, t.dir)
		t.loaded = true
	}
	return t.files[filepath.ToSlash(rel)], t.err
}

func (t *trackedFiles) warnOnce() {
	if t.warned {
		return
	}
	t.warned = true
	t.o.logf("warning: git could not list what the branch tracks, so no file that might be tracked is copied: %v", t.err)
}

func lockReason(wt stack.Worktree) string {
	if wt.LockReason == "" {
		return ""
	}
	return " (" + wt.LockReason + ")"
}
