package config

import (
	"fmt"
	"strings"
)

// WorktreeincludeFile is Claude Code's convention, read from the main checkout.
const WorktreeincludeFile = ".worktreeinclude"

type Project struct {
	Dir        string `json:"dir"`
	BaseBranch string `json:"base_branch,omitempty"`
	Dump       bool   `json:"dump,omitempty"`
	// GitContainer creates the .git-container symlinks. Opt-in: it only helps
	// projects whose compose bind-mounts the git directory into a container
	// (macOS/VirtioFS cannot mount the pointer file a linked worktree uses).
	GitContainer bool `json:"git_container,omitempty"`
	// Worktreeinclude copies the git-ignored files of the project's .worktreeinclude
	// into each worktree. Off by default: it copies local secrets.
	Worktreeinclude bool `json:"worktreeinclude,omitempty"`
	// PortOffset shifts every rebased port: the formula knows only the default
	// port, the index and the stride, so without it two projects whose database
	// listens on 5432 clash. Zero for the first, which keeps its ports.
	PortOffset int `json:"port_offset,omitempty"`
	// WorktreeIndices pins each branch to the index its stack was created with.
	// Deriving it from git's listing order, which resorts alphabetically, would
	// renumber running stacks: the index feeds ports and the compose project name.
	WorktreeIndices map[string]int `json:"worktree_indices,omitempty"`
	// Profiles name subsets of the compose services a stack may start, e.g.
	// {"light": ["db", "backend"]}. Unlike compose's own profiles, a choice the
	// team made once in the compose file, these are a worktree's: hence here.
	Profiles map[string][]string `json:"profiles,omitempty"`
	// ProfileDescriptions say when to pick a profile ("the Celery tasks"),
	// which its services alone do not; `wtm project profiles` shows them.
	ProfileDescriptions map[string]string `json:"profile_descriptions,omitempty"`
	// WorktreePaths is where each of those branches stood when its index was
	// recorded. A branch switch drops the old name from `git worktree list`; the
	// path tells that apart from a worktree that really vanished.
	WorktreePaths map[string]string `json:"worktree_paths,omitempty"`
	// PostCreate runs in the application container once a new worktree's stack
	// answers, e.g. "python manage.py seed_data". For a seed replayed per
	// worktree; one that can live in the dump goes in migrate_command instead.
	PostCreate string `json:"post_create,omitempty"`
	// ReadyTimeout is how long a new worktree waits for a service before
	// post_create runs, ReadyInterval how often it asks, both as durations
	// ("2m", "10s"). Empty takes the built-in ones: a database is not an app.
	ReadyTimeout  string `json:"ready_timeout,omitempty"`
	ReadyInterval string `json:"ready_interval,omitempty"`
	// Copy lists the files git leaves out that a worktree still needs, as
	// patterns relative to the project root (".env.local", "config/*.local.json").
	// The *.env files are copied without being named here.
	Copy []string `json:"copy,omitempty"`
	// RunEnv is what `wtm run` and `wtm env` set for host commands, as
	// {"DATABASE_URL": "postgresql://u:p@localhost:{{port:db:5432}}/app"}: a
	// literal port has no variable name, so a script cannot find its new port.
	RunEnv map[string]string `json:"run_env,omitempty"`
	Backup *Backup           `json:"backup,omitempty"`
}

const (
	DefaultDBService = "db"
	DefaultDBUser    = "postgres"
	DefaultDBEngine  = "postgres"
	// DefaultDBPath is Django's convention, the most common sqlite layout.
	DefaultDBPath = "db.sqlite3"
	// DefaultMigrationsPath covers Django's app/migrations, Prisma's
	// prisma/migrations and MikroORM's src/database/migrations.
	DefaultMigrationsPath = "*migrations/*"
	// DatabasePlaceholder is replaced by the throwaway database name in
	// migrate_command and in every env value.
	DatabasePlaceholder = "{{database}}"
)

// Backup describes how to rebuild a schema. Everything here differs from one
// project to the next: four real projects gave four migration commands, three
// app service names and two ways of telling the app which database to use.
type Backup struct {
	DBService string `json:"db_service,omitempty"` // default "db"
	DBUser    string `json:"db_user,omitempty"`    // default "postgres"
	// DBEngine names the database engine (see internal/dbengine). Empty means
	// postgres, which is what every project registered before this field
	// existed means.
	DBEngine string `json:"db_engine,omitempty"`
	// DBPath is where a file-based engine's database lives, relative to the
	// project root. The dump is copied there in each worktree. Ignored by
	// server engines.
	DBPath     string `json:"db_path,omitempty"`
	AppService string `json:"app_service,omitempty"` // required
	// DepsCommand runs before the migration in the disposable container, for
	// projects that install their dependencies at container startup rather
	// than baking them into the image (a fresh container has none).
	DepsCommand string `json:"deps_command,omitempty"`
	// MigrateCommand builds the schema, e.g. "python manage.py migrate",
	// "npx prisma migrate deploy", "mikro-orm migration:up". Required.
	MigrateCommand string `json:"migrate_command,omitempty"`
	// StartDependencies brings up the application service's depends_on for the
	// refresh, for a migrate_command that also seeds and needs a cache or object
	// storage. Off by default; the refresh takes down whatever it started.
	StartDependencies bool `json:"start_dependencies,omitempty"`
	// ExtraDatabases are other databases of the same server dumped and restored
	// with the main one (an identity provider's). Their name is fixed in compose,
	// out of {{database}}'s reach, so they are dumped as the refresh leaves them.
	ExtraDatabases []string `json:"extra_databases,omitempty"`
	// MigrationsPath is the git pathspec of the migration files, used to tell
	// whether a dump has fallen behind. The default matches the layout of
	// Django, Prisma and MikroORM alike.
	MigrationsPath string `json:"migrations_path,omitempty"`
	// Env tells the app which database to target: {"DB_NAME": "{{database}}"}
	// or {"DATABASE_URL": "postgresql://user:pass@db:5432/{{database}}"}.
	Env map[string]string `json:"env,omitempty"`
}

func (p Project) BackupConfig() Backup {
	b := Backup{}
	if p.Backup != nil {
		b = *p.Backup
	}
	if b.DBService == "" {
		b.DBService = DefaultDBService
	}
	if b.DBUser == "" {
		b.DBUser = DefaultDBUser
	}
	if b.DBEngine == "" {
		b.DBEngine = DefaultDBEngine
	}
	if b.DBPath == "" {
		b.DBPath = DefaultDBPath
	}
	if b.MigrationsPath == "" {
		b.MigrationsPath = DefaultMigrationsPath
	}
	return b
}

func (b Backup) Validate() error {
	var missing []string
	if b.AppService == "" {
		missing = append(missing, "app_service")
	}
	if b.MigrateCommand == "" {
		missing = append(missing, "migrate_command")
	}
	if len(missing) > 0 {
		return fmt.Errorf("incomplete backup configuration, missing %s (fill in the project's `backup` entry in config.json)", strings.Join(missing, " and "))
	}
	if len(b.ExtraDatabases) > 0 && b.DBEngine != "" && b.DBEngine != "postgres" {
		return fmt.Errorf("extra_databases is supported with postgres only, not %s", b.DBEngine)
	}
	return ValidateExtraDatabases(b.ExtraDatabases)
}

// ValidateExtraDatabases guards names that end up in the restore shell script.
func ValidateExtraDatabases(dbs []string) error {
	for _, db := range dbs {
		if err := ValidateIdentifier("extra database", db); err != nil {
			return err
		}
	}
	return nil
}

func Expand(s, database string) string {
	return strings.ReplaceAll(s, DatabasePlaceholder, database)
}
