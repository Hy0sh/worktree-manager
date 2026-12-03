package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ProjectUpdate carries the fields an edit actually names. A nil pointer means
// "leave it alone": an edit must not reset what it says nothing about, the port
// offset and the recorded worktree indices first of all.
type ProjectUpdate struct {
	Dir          *string
	BaseBranch   *string
	Dump         *bool
	GitContainer *bool
	// Worktreeinclude switches the .worktreeinclude copy on or off.
	Worktreeinclude *bool
	PostCreate      *string

	ReadyTimeout  *string
	ReadyInterval *string
	// Profiles replaces the whole set when given, for the same reason Env does:
	// merging name by name would leave no way to drop a profile.
	Profiles            map[string][]string
	ProfileDescriptions map[string]string
	// Copy replaces the whole list when given, an empty one included.
	Copy []string
	// RunEnv replaces the whole set when given, like Env.
	RunEnv map[string]string

	DBService         *string
	DBUser            *string
	DBEngine          *string
	DBPath            *string
	AppService        *string
	DepsCommand       *string
	MigrateCommand    *string
	StartDependencies *bool
	MigrationsPath    *string
	// ExtraDatabases replaces the whole list when given, an empty one included.
	ExtraDatabases []string
	// Env replaces the whole set when given: a map merged field by field
	// would leave no way to drop a variable.
	Env map[string]string
}

// IsEmpty reports an update that names nothing, which is how a command tells
// "change this one field" from "walk me through the settings".
func (u ProjectUpdate) IsEmpty() bool {
	return u.Dir == nil && u.BaseBranch == nil && u.Dump == nil &&
		u.GitContainer == nil && u.Worktreeinclude == nil && u.PostCreate == nil && u.ReadyTimeout == nil &&
		u.ReadyInterval == nil && u.Profiles == nil && u.ProfileDescriptions == nil &&
		u.Copy == nil && u.RunEnv == nil && !u.touchesBackup()
}

type FieldChange struct {
	Field string
	From  string
	To    string
}

// Apply returns the edited project along with what actually changed. A field
// set to the value it already had is not a change and is not reported.
func (u ProjectUpdate) Apply(p Project) (Project, []FieldChange) {
	var changes []FieldChange
	str := func(field string, target *string, given *string) {
		if given == nil || *given == *target {
			return
		}
		changes = append(changes, FieldChange{field, *target, *given})
		*target = *given
	}
	boolean := func(field string, target *bool, given *bool) {
		if given == nil || *given == *target {
			return
		}
		changes = append(changes, FieldChange{field, fmt.Sprint(*target), fmt.Sprint(*given)})
		*target = *given
	}

	str("dir", &p.Dir, u.Dir)
	str("base_branch", &p.BaseBranch, u.BaseBranch)
	boolean("dump", &p.Dump, u.Dump)
	boolean("git_container", &p.GitContainer, u.GitContainer)
	boolean("worktreeinclude", &p.Worktreeinclude, u.Worktreeinclude)
	str("post_create", &p.PostCreate, u.PostCreate)
	str("ready_timeout", &p.ReadyTimeout, u.ReadyTimeout)
	str("ready_interval", &p.ReadyInterval, u.ReadyInterval)
	if u.Profiles != nil && !maps.EqualFunc(p.Profiles, u.Profiles, slices.Equal) {
		changes = append(changes, FieldChange{"profiles", fmt.Sprint(p.Profiles), fmt.Sprint(u.Profiles)})
		p.Profiles = u.Profiles
	}
	if u.ProfileDescriptions != nil && !maps.Equal(p.ProfileDescriptions, u.ProfileDescriptions) {
		changes = append(changes, FieldChange{"profile_descriptions",
			fmt.Sprint(p.ProfileDescriptions), fmt.Sprint(u.ProfileDescriptions)})
		p.ProfileDescriptions = u.ProfileDescriptions
	}
	if u.Copy != nil && !slices.Equal(p.Copy, u.Copy) {
		changes = append(changes, FieldChange{"copy", strings.Join(p.Copy, ", "), strings.Join(u.Copy, ", ")})
		p.Copy = u.Copy
	}
	if u.RunEnv != nil && !maps.Equal(p.RunEnv, u.RunEnv) {
		// Keys only, for the same reason as env.
		changes = append(changes, FieldChange{"run_env",
			fmt.Sprint(slices.Sorted(maps.Keys(p.RunEnv))), fmt.Sprint(slices.Sorted(maps.Keys(u.RunEnv)))})
		p.RunEnv = u.RunEnv
	}

	if !u.touchesBackup() {
		return p, changes
	}
	// A project registered without any backup settings gets the section on
	// its first backup flag rather than an error.
	b := Backup{}
	if p.Backup != nil {
		b = *p.Backup
	}
	str("db_service", &b.DBService, u.DBService)
	str("db_user", &b.DBUser, u.DBUser)
	str("db_engine", &b.DBEngine, u.DBEngine)
	str("db_path", &b.DBPath, u.DBPath)
	str("app_service", &b.AppService, u.AppService)
	str("deps_command", &b.DepsCommand, u.DepsCommand)
	str("migrate_command", &b.MigrateCommand, u.MigrateCommand)
	boolean("start_dependencies", &b.StartDependencies, u.StartDependencies)
	str("migrations_path", &b.MigrationsPath, u.MigrationsPath)
	if u.ExtraDatabases != nil && !slices.Equal(b.ExtraDatabases, u.ExtraDatabases) {
		changes = append(changes, FieldChange{"extra_databases",
			strings.Join(b.ExtraDatabases, ", "), strings.Join(u.ExtraDatabases, ", ")})
		b.ExtraDatabases = u.ExtraDatabases
	}
	if u.Env != nil && !maps.Equal(b.Env, u.Env) {
		// Keys only: a DATABASE_URL carries its password, and agents run wtm
		// with their transcripts recording everything it prints.
		changes = append(changes, FieldChange{"env",
			fmt.Sprint(slices.Sorted(maps.Keys(b.Env))), fmt.Sprint(slices.Sorted(maps.Keys(u.Env)))})
		b.Env = u.Env
	}
	p.Backup = &b
	return p, changes
}

func (u ProjectUpdate) touchesBackup() bool {
	return u.DBService != nil || u.DBUser != nil || u.DBEngine != nil ||
		u.DBPath != nil || u.AppService != nil || u.DepsCommand != nil ||
		u.MigrateCommand != nil || u.StartDependencies != nil ||
		u.MigrationsPath != nil || u.ExtraDatabases != nil || u.Env != nil
}
