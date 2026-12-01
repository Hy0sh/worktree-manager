package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/Hy0sh/worktree-manager/internal/execx"
	"github.com/Hy0sh/worktree-manager/internal/stack"
)

// portHolder is one published port a worktree stack would take, and who takes
// it, project included: the clash may be across projects or within one.
type portHolder struct {
	Port    int
	Project string
	Branch  string
	Label   string
}

// portClashes reports the ports two different projects would both publish. The
// offset step is smaller than the spread of the default ports it shifts, so two
// stacks can refuse to start together on a bind error naming neither of them.
func portClashes(holders []portHolder) []string {
	byPort := map[int][]portHolder{}
	for _, h := range holders {
		byPort[h.Port] = append(byPort[h.Port], h)
	}
	var ports []int
	for port, hs := range byPort {
		projects := map[string]bool{}
		for _, h := range hs {
			projects[h.Project] = true
		}
		if len(projects) > 1 {
			ports = append(ports, port)
		}
	}
	sort.Ints(ports)

	var out []string
	for _, port := range ports {
		hs := byPort[port]
		sort.Slice(hs, func(i, j int) bool {
			if hs[i].Project != hs[j].Project {
				return hs[i].Project < hs[j].Project
			}
			return hs[i].Branch < hs[j].Branch
		})
		who := make([]string, 0, len(hs))
		for _, h := range hs {
			who = append(who, fmt.Sprintf("%s/%s %s", h.Project, h.Branch, h.Label))
		}
		out = append(out, fmt.Sprintf("port %d is claimed by %s", port, strings.Join(who, " and ")))
	}
	return out
}

// staleIndex names one recorded index no worktree stands behind, and the
// project that recorded it: what `wtm remove <project> <branch>` releases.
type staleIndex struct {
	Project string
	Branch  string
	Index   int
}

func (a *app) staleIndices(rws []repoWorktrees) []staleIndex {
	var out []staleIndex
	for _, rw := range rws {
		p := a.cfg.Projects[rw.Name]
		for _, branch := range rw.Stale {
			out = append(out, staleIndex{Project: rw.Name, Branch: branch, Index: p.WorktreeIndices[branch]})
		}
	}
	return out
}

// anonymousVolumeFilters find the volumes an image created on its own, which no
// container mounts. Kept as the filters rather than a list of 64-character ids,
// since that is also the command a reader can copy.
var anonymousVolumeFilters = []string{"--filter", "dangling=true",
	"--filter", "label=com.docker.volume.anonymous"}

// anonymousVolumeCommand is what drops them, and what both commands print.
const anonymousVolumeCommand = "docker volume rm $(docker volume ls -q " +
	"--filter dangling=true --filter label=com.docker.volume.anonymous)"

func (a *app) anonymousVolumeIDs(ctx context.Context) []string {
	res, err := a.runner.Run(ctx, execx.Cmd{Name: "docker",
		Args: append([]string{"volume", "ls", "-q"}, anonymousVolumeFilters...)})
	if err != nil {
		return nil
	}
	return strings.Fields(res.Stdout)
}

// abandonedBranch reads the branch out of a directory git has forgotten. The
// path is all that is left of it, and wtm always creates <root>/<branch>.
func abandonedBranch(projectDir, path string) string {
	root := stack.WorktreesRoot(projectDir) + string(os.PathSeparator)
	return filepath.ToSlash(strings.TrimPrefix(path, root))
}

// orphanStack is one compose project of a worktree that no longer exists, and
// the registered project whose repository stands in as compose's working
// directory: `-p` alone finds the containers by label.
type orphanStack struct {
	Project string
	Stack   string
}

// The three below answer nothing at all when docker cannot be reached, which a
// caller cannot tell from a machine that holds no leftovers. That suits all
// of them: the report has nothing to print, and the cleanup nothing to drop.
func (a *app) orphanVolumeNames(ctx context.Context, rws []repoWorktrees) []string {
	return a.orphanNames(ctx, rws, "_", "volume", "ls", "-q")
}

// orphanDepsVolumes lists the labelled dependency volumes whose lockfile no
// worktree or main checkout has any more. Held back when a project could not be
// listed: its live volumes would read as orphans.
func (a *app) orphanDepsVolumes(ctx context.Context, rws []repoWorktrees) []string {
	if len(rws) != len(a.cfg.Projects) {
		return nil
	}
	res, err := a.runner.Run(ctx, execx.Cmd{Name: "docker", Args: []string{"volume", "ls",
		"--filter", "label=wtm.deps-key", "--filter", "dangling=true",
		"--format", `{{.Name}}` + "\t" + `{{.Label "wtm.deps-key"}}`}})
	if err != nil {
		return nil
	}
	live := liveDepsKeys(rws)
	var out []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		name, key, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if ok && key != "" && !live[key] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// depsKeyTag is the shape of WTM_DEPS_KEY. A wtm.shared image tagged otherwise
// ("local", "latest") was not named after a lockfile and is never collected.
var depsKeyTag = regexp.MustCompile(`^[0-9a-f]{12}$`)

// orphanDepsImages lists the wtm.shared images whose tag is the key of a
// lockfile no worktree or main checkout has any more: `wtm remove` spares them
// on purpose, so nothing else ever drops them, at several GB per lockfile.
func (a *app) orphanDepsImages(ctx context.Context, rws []repoWorktrees) []string {
	if len(rws) != len(a.cfg.Projects) {
		return nil
	}
	res, err := a.runner.Run(ctx, execx.Cmd{Name: "docker", Args: []string{"images",
		"--filter", "label=wtm.shared", "--format", `{{.Repository}}:{{.Tag}}`}})
	if err != nil {
		return nil
	}
	live := liveDepsKeys(rws)
	var out []string
	for _, name := range strings.Fields(res.Stdout) {
		i := strings.LastIndex(name, ":")
		if tag := name[i+1:]; i > 0 && depsKeyTag.MatchString(tag) && !live[tag] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

func liveDepsKeys(rws []repoWorktrees) map[string]bool {
	live := map[string]bool{}
	for _, rw := range rws {
		for _, k := range rw.DepsKeys {
			live[k] = true
		}
	}
	return live
}

// An untagged leftover of a rebuild carries no "<project>-<service>" name at
// all, and stays for `docker image prune`.
func (a *app) orphanImageNames(ctx context.Context, rws []repoWorktrees) []string {
	return a.orphanNames(ctx, rws, "-", "images", "--format", "{{.Repository}}")
}

func (a *app) orphanNames(ctx context.Context, rws []repoWorktrees, sep string, args ...string) []string {
	res, err := a.runner.Run(ctx, execx.Cmd{Name: "docker", Args: args})
	if err != nil {
		return nil
	}
	all := strings.Fields(res.Stdout)
	var out []string
	for _, rw := range rws {
		out = append(out, rw.orphans(all, sep)...)
	}
	return out
}

// orphanStackNames lists the containers of worktrees that no longer exist. A
// container's only trace of its stack is a compose label, so neither the volume
// nor the image sweep can see one: they read names.
func (a *app) orphanStackNames(ctx context.Context, rws []repoWorktrees) []orphanStack {
	res, err := a.runner.Run(ctx, execx.Cmd{
		Name: "docker",
		Args: []string{"ps", "-a", "--format", `{{.Label "com.docker.compose.project"}}`},
	})
	if err != nil {
		return nil
	}
	all := strings.Fields(res.Stdout)
	var out []orphanStack
	for _, rw := range rws {
		for _, name := range rw.orphanStacks(all) {
			out = append(out, orphanStack{Project: rw.Name, Stack: name})
		}
	}
	return out
}

// orphans answers nothing while a worktree of the project has no recorded index:
// it cannot be turned into the compose project name that would claim its
// volumes, and a wrong `docker rmi` costs a live worktree.
func (rw repoWorktrees) orphans(all []string, sep string) []string {
	if len(rw.Unindexed) > 0 {
		return nil
	}
	return unclaimed(all, rw.Repo, sep, rw.Live)
}

// orphanStacks holds back on an unindexed worktree for the same reason as
// orphans, and the stake is higher: taking a live worktree's stack down.
func (rw repoWorktrees) orphanStacks(all []string) []string {
	if len(rw.Unindexed) > 0 {
		return nil
	}
	return unclaimedProjects(all, rw.Repo, rw.Live)
}

// unclaimed keeps the names built on a worktree project of repoName that none of
// the live projects owns. sep is what compose puts between the project and the
// resource: "_" for a volume, "-" for an image repository.
func unclaimed(all []string, repoName, sep string, live []string) []string {
	prefix := stack.WorktreePrefix(repoName)
	var out []string
	for _, name := range all {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		claimed := false
		for _, project := range live {
			if strings.HasPrefix(name, project+sep) {
				claimed = true
				break
			}
		}
		if !claimed {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// unclaimedProjects keeps the compose projects of repoName's worktrees that no
// live worktree owns. A container label is the project name itself, where a
// volume or image name only starts with it: equality, not unclaimed's prefix.
func unclaimedProjects(all []string, repoName string, live []string) []string {
	prefix := stack.WorktreePrefix(repoName)
	seen := map[string]bool{}
	var out []string
	for _, name := range all {
		if !strings.HasPrefix(name, prefix) || seen[name] || slices.Contains(live, name) {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// intraProjectClashes reports the ports two worktrees of the same project would
// both publish. The allocator skips clashing indices, but worktrees recorded
// before it did can still overlap; portStride spreads them.
func intraProjectClashes(holders []portHolder) []string {
	type key struct {
		project string
		port    int
	}
	byKey := map[key][]portHolder{}
	for _, h := range holders {
		k := key{h.Project, h.Port}
		byKey[k] = append(byKey[k], h)
	}
	var keys []key
	for k, hs := range byKey {
		branches := map[string]bool{}
		for _, h := range hs {
			branches[h.Branch] = true
		}
		if len(branches) > 1 {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].project != keys[j].project {
			return keys[i].project < keys[j].project
		}
		return keys[i].port < keys[j].port
	})
	var out []string
	for _, k := range keys {
		hs := byKey[k]
		sort.Slice(hs, func(i, j int) bool { return hs[i].Branch < hs[j].Branch })
		who := make([]string, 0, len(hs))
		for _, h := range hs {
			who = append(who, h.Branch+" "+h.Label)
		}
		out = append(out, fmt.Sprintf("%s: port %d is claimed by %s", k.project, k.port, strings.Join(who, " and ")))
	}
	return out
}
