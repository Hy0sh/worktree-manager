# Changelog

What changed between published versions, and why. Versions follow
[semantic versioning](https://semver.org): a major bump breaks a command, a
flag or the `config.json` format, a minor bump carries new commands or new
behaviour, a patch bump carries fixes.

## [Unreleased]

### Added

- A project can set `worktreeinclude` (`wtm project edit <project>
  --worktreeinclude`; the questions of `wtm project create` without `--dir` and
  of `edit` without flags ask when the file exists or the setting is on). Once
  on, the `.worktreeinclude` at the root of the main checkout lists the
  git-ignored files (`.env.local`, local configs) copied into each worktree on
  create, `start`, `adopt` and `switch`, on top of the project's `copy` list.
  Same `.gitignore` syntax as Claude Code's, but a file must also be ignored by
  git, and a file inside an ignored directory is reached by any pattern
  matching it. Off by default; `wtm create` notes a `.worktreeinclude` it did
  not apply.

### Changed

- When git cannot say which files the branch tracks, `copy` now skips the files
  it would have copied and says so once, instead of copying them over a file the
  branch may version.

## [1.8.1] - 2026-12-01

### Fixed

- `wtm clean` without a project drops the `wtm.shared` images tagged with a
  lockfile key no worktree nor main checkout uses any more, and `wtm doctor`
  lists them. `wtm remove` spares those images on purpose, so a swarm of
  worktrees whose lockfiles kept changing piled up several GB per key.

## [1.8.0] - 2026-11-18

### Added

- `wtm logs` takes `--tail N`, `--since`, `--no-follow` and a repeatable
  `--service`, so a script reads one service's last minute and exits instead
  of going through `wtm run <branch> -- docker compose logs`.

### Fixed

- A shared volume whose fill was cut short, a wtm killed mid-copy included,
  is now dropped and filled again by the next start, under the same lock.
  wtm notes each fill in progress under `~/.config/wtm/seeding/` and clears
  the note when the copy ends. A volume still mounted by a running stack
  cannot be dropped: the start stops and says so.

## [1.7.1] - 2026-11-18

### Fixed

- A shared external volume wtm creates is now filled before any container
  mounts it: a throwaway `docker compose run` of the first service mounting it
  copies the image content, under a lock every wtm on the machine shares.
  Docker used to fill it on first mount, a copy of minutes on a big
  `node_modules`, and a second stack of the same lockfile starting meanwhile
  mounted a partial tree (`Cannot find module` on a file copied late). A
  failed fill drops the volume, which docker would never fill again.

## [1.7.0] - 2026-11-18

### Added

- `WTM_DEPS_EXTERNAL=true` on every compose call, in `wtm env` and in
  `wtm run`, so a compose file can write
  `external: ${WTM_DEPS_EXTERNAL:-false}` on its dependency volumes: external
  under wtm, created by compose itself with a bare `docker compose up`.
- A dependency volume wtm creates carries the label `wtm.deps-key=<key>` when
  its name contains the lockfile key. `wtm doctor` lists those that no
  container mounts and that no worktree, nor any registered project's main
  checkout, uses any more, and `wtm clean` without a project drops them.
  Volumes created by an earlier wtm carry no label and stay manual
  (`docker volume rm`).
- Every `down` of a stack now carries `WTM_DEPS_EXTERNAL`, so `--volumes` never
  treats a dependency volume as owned by the project.

## [1.6.0] - 2026-11-17

### Added

- `run_env`, set with `wtm project edit --run-env`: variables that `wtm run`,
  `wtm create --run` and `wtm env` set for host commands, whose values can name
  a port of the worktree as `{{port:<service>:<container port>}}`. A script
  reaches a literal port, which has no variable of its own, without falling
  back to the main stack's. A template that does not resolve stops the command.
- Release archives carry a build provenance attestation, checked with
  `gh attestation verify`. `wtm update` still checks `SHA256SUMS` only.

### Changed

- Building from source takes Go 1.26.7 or later: lipgloss 2.1.0 requires it.
- `--help` prints `[=true|false]` after every boolean flag, which pflag 1.1.0
  does unconditionally. Parsing is unchanged.
- A release is only published once the unit tests and `go vet` pass on the tag.

## [1.5.0] - 2026-11-17

### Added

- Every compose call of a stack gets `WTM_DEPS_KEY`, a hash of the lockfiles
  at the worktree root, and wtm creates the `external` volumes the stack names
  before `up`. A compose file naming its dependency volumes after the key lets
  every stack on one lockfile mount the same seeded copy: a fresh stack no
  longer copies its dependency tree, which took minutes on a monorepo.
- `wtm remove` keeps the images labelled `wtm.shared`, so the next stack does
  not unpack a shared dependency image again.

## [1.4.1] - 2026-11-06

### Fixed

- A root compose file that only pulls its services in through `include:` got
  no port remapped: wtm read the root file's `services:` alone, so a worktree
  published the main stack's ports and failed with "port is already
  allocated". Included files are now read too, nested ones and both `include`
  forms, each path resolved from the file that includes it; so are the
  stepper's service list, `depends_on` and the `container_name` check.

## [1.4.0] - 2026-11-02

### Added

- A command run in a terminal prints, on stderr under its output, the
  `wtm update` to run when a newer release is published. The lookup happens at
  most once a day in the background and is cached in `latest.json` next to
  `config.json`, so no command waits on the network. Nothing is printed or
  looked up when stdout or stderr is not a terminal, which keeps scripts and
  agents untouched; `WTM_NO_UPDATE_CHECK=1` turns it off.
- `wtm tui` shows the same line under its keys, asked again with each
  refresh: a dashboard left open all day sees a release come out.

## [1.3.0] - 2026-10-19

### Added

- `extra_databases` (`--extra-database`, repeatable) backs up other databases
  of the same Postgres server along with the main one, for a seed that also
  writes to, say, an identity provider's database. They are dumped as the
  refresh leaves them, since their name sits in compose out of `{{database}}`'s
  reach, and every new worktree restores them, creating any that is missing. A
  refresh publishes the whole set or nothing, and `wtm backup remove` deletes
  them with the main dump. A project without the setting behaves as before.

## [1.2.0] - 2026-10-19

### Added

- `wtm update` replaces the running binary with the latest release built for
  its platform, once the archive matches its `SHA256SUMS` line and the binary
  inside reports the published tag; `--check` only says whether one is out.
  It needs neither Go nor `gh`, and a symbolic link to wtm is kept.

### Changed

- `wtm doctor` points at `wtm update` when a newer release is published. The
  hint about where `go install` writes is gone with it: the update replaces the
  binary being run, wherever it lives.

## [1.1.0] - 2026-10-19

### Added

- `wtm remove --merged` removes the clean worktrees whose branch a merge commit
  brought into the base, after printing why each one goes or stays. A
  fast-forwarded branch is kept, since nothing tells it from one created a
  minute ago; so are squashed and rebased ones, whose commits the base does not
  hold.
- `wtm doctor` reports the dumps commits to the migrations have overtaken,
  with the `wtm backup refresh` that catches each one up. Only `backup list`
  and `create` used to say so.

## [1.0.0] - 2026-10-16

The commands, their flags and the `config.json` format are now stable: from
here, breaking any of them takes a major version.

### Fixed

- `wtm doctor` pointed at `go install ...@latest` even when that could not
  change the wtm being run: a copy on the PATH ahead of `GOPATH/bin` kept its
  old version while the upgrade exited 0. When it reports a newer release, it
  now also says where `go install` writes if the running binary is elsewhere,
  and which link to put in its place.

## [0.28.0] - 2026-10-16

### Changed

- The `wtm tui` dashboard runs on bubbletea 2.1.0 (from 2.0.10), which falls
  back to default dimensions when the terminal reports a 0x0 size and no
  longer risks a deadlock of its signal handling on exit.
  `golang.org/x/term` moves to 0.47.0.

## [0.27.1] - 2026-10-07

### Fixed

- A `wtm backup refresh` stopped by Ctrl-C or SIGTERM left behind what it had
  started: the database container, the temporary database and the network.
  The signal killed wtm before its cleanup ran. It now cancels the refresh,
  interrupts the running command (so `compose run --rm` still removes its
  container) and takes down what it started; a second Ctrl-C quits at once.

## [0.27.0] - 2026-10-04

### Fixed

- `wtm stop` leaked the stack's anonymous volumes, a batch per stop and start:
  it ran `docker compose down`, which removes the containers and leaves their
  anonymous volumes behind, and the next up mounts fresh ones. It now runs
  `docker compose stop`, so the containers, and those volumes, come back on the
  next start. `wtm remove` still takes everything down with `--volumes`. What
  earlier versions leaked is what `wtm doctor` reports as anonymous volumes no
  container mounts; its command drops them.
- A worktree switched by a bare `git switch` stranded its stack, still filed
  under the old branch: `stop`, `start` and `remove` answered "no worktree for
  branch" under either name, `wtm list` offered the worktree for adoption, and
  adopting it gave the directory a second stack. A stack now belongs to the
  directory it was started in: the branch the worktree holds reaches it (the
  old one too, while no other worktree has it checked out), `remove` takes it
  and keeps the checkout, `list` shows it as `old (now on new)`, `adopt` refuses
  with the `wtm switch` that moves it, and a removal create's sweep inferred
  refuses a worktree that still stands. A branch checked out in another
  worktree since no longer reaches the stack it left behind.
- An adopted worktree switched that way was reported as stale by `wtm doctor`
  and its stack as an orphan: once that stack was stopped the next `wtm create`
  released its index, and `wtm clean` took the stack down, database included.
  It is now reported as switched, with the command that moves its stack, and
  neither touches it.
- Two worktrees given an index at the same moment (two agents adopting at once)
  could still publish the same host port with a stride of 1: the registry lock
  kept them off the same index, but each checked its ports against a registry
  read before the other recorded its own. The check now reads the registry the
  lock holds.
- `wtm project remove` refused a project whose wtm-created worktrees remained,
  but not one with adopted worktrees left: those, on the same port offset, went
  unseen, and the freed offset could go to the next project.

### Security

- No link out of the project is followed any more when reading into a worktree:
  a ports file a branch committed (a link to a host file, say) was spliced into
  the compose override when the project publishes no port, a symlinked compose
  override in the main checkout was copied without the containment check the
  `.env` files get, and the SQLite refresh collected the file the migration
  container left even when it was a link.

## [0.26.0] - 2026-10-02

### Added

- `wtm switch <branch> [--from <ref>]` moves an adopted worktree to another
  branch, typed from inside it, without moving or removing the directory. git
  goes first, so a refused checkout leaves the old stack as it was; then the
  old branch's stack goes down with its volumes, its index is handed to the new
  branch, and a fresh stack comes up on the restored dump, on the same ports.
  Uncommitted changes to tracked files refuse it before anything moves, it never
  asks a question, and rerunning it finishes a switch that failed halfway, or
  re-keys a worktree a bare `git switch -c` already moved. It takes the same
  `--profile`, `--no-start`, `--no-post-create`, `--run` and `--exec` as adopt.

## [0.25.0] - 2026-10-02

### Added

- `a` in `wtm tui` adopts the selected worktree left to adopt. The dashboard
  asks first, naming the checkout and what wtm writes there, since `wtm adopt`
  with no terminal refuses to write into one, then runs `wtm adopt -y` in the
  output panel. Tight memory is told in the same question, and only a `y` to it
  passes `--ignore-memory`. A worktree on a detached HEAD is turned away with
  the `git switch -c` that fixes it.

### Changed

- In `wtm tui`, `s`, `x` and `d` no longer leave the dashboard: the verb's
  output runs in a panel under the table, which keeps refreshing, so a row
  turns `up` while the start is still printing. The memory question `wtm start`
  asks at a terminal is asked by the dashboard before it starts, `y` then
  passing `--ignore-memory`. While a verb runs, the other verbs and quitting
  are held, ctrl+c interrupts it and a second one kills it, and the output
  stays until `esc` or the next verb. The shell and the logs still take the
  terminal.

## [0.24.0] - 2026-09-29

### Added

- In `wtm tui`, `o` moves the cursor onto the selected worktree's urls and
  `enter` opens the one it is on in the browser, through `open` on macOS and
  `xdg-open` elsewhere. The urls are also terminal hyperlinks, which a
  cmd+click opens where the terminal supports them.

## [0.23.0] - 2026-09-29

### Added

- `wtm tui [project]` opens a dashboard of the project's worktrees for a
  terminal left open beside the agents: what `wtm list` prints, refreshed every
  five seconds and on `r`, with the addresses of the selected worktree. `s`,
  `x` and `d` start, stop and remove the selected worktree, `enter` opens a
  shell in it and `l` follows its logs, each by handing the terminal to the wtm
  verb itself. A removal says first what it takes, uncommitted changes and lock
  included, and passes `--force` only when those call for it. A failed verb
  holds its output until enter. A listing slower than the interval delays the
  next one instead of piling up, and the last answer stays on screen when
  docker does not reply.
- `wtm logs [project] [branch]` follows the logs of the worktree's stack from
  its last 200 lines, which is what `l` runs in the dashboard.

### Fixed

- An adopted worktree on a detached HEAD, a rebase stopped on a conflict for
  one, keeps its branch: `exec`, `env` and `run` reach it, and `doctor` no
  longer reads it as stale. It did, and a `clean -y` from another session's
  SessionEnd hook took its stack and database down.

## [0.22.0] - 2026-09-29

### Added

- `start` and `wtm ports` print the addresses a reverse proxy routes to each
  service, in a `urls` block ahead of the ports: Traefik's router rules and
  entrypoints, nginx-proxy's `VIRTUAL_HOST`, caddy-docker-proxy's `caddy`
  labels. The proxy is told by its image: nothing to declare in the project.

### Removed

- The `wtm.url` label, added in 0.20.0. It asked every project for a line of
  wtm in its compose file, and anyone to know it existed, where the proxy's own
  routes now say the same.

### Fixed

- A new worktree no longer takes an index whose ports another project's
  worktree already publishes. Offsets step by 1000, less than the spread of
  default ports, so a 3000 at offset 5000 met an 8000 at offset 0 and docker
  refused the bind; the index is now skipped, naming the other worktree.

## [0.21.0] - 2026-09-28

### Added

- A project can list the files git leaves out that each worktree still needs,
  in `copy` (`wtm project create|edit --copy <pattern>`, repeatable): a
  `.env.local`, an editor's local settings. Only the `*.env` files followed a
  worktree before. A match git tracks keeps the branch's version, and a
  symlink leading out of the project is not followed.
- `wtm list` shows each worktree's compose project, the name `docker compose -p`
  and `docker compose ls` go by, which wtm printed nowhere. The column comes
  before STATUS and PATH, which stay the last two.
- Typed from a worktree, `wtm ports`, `path`, `env`, `exec` and `run` take its
  branch when none is named: `wtm ports`, `wtm run -- claude`.
- `wtm env [branch]` prints what `wtm run` sets as `export` lines, for
  `eval "$(wtm env)"` or a direnv `.envrc`. The generated override carries the
  project name and the ports, but no compose file can set an interpolation
  variable: a URL built from `${HTTP_PORT}` needs this.

### Fixed

- A bare `docker compose` typed in a worktree, from a shell or an IDE, reaches
  the worktree's stack and no longer the main one. A compose file reading its
  `name:` from a versioned `.env` gave the worktree the main stack's name, so a
  `docker compose down` there took the main stack down. wtm now writes a
  `compose.override.yaml` in the worktree, which compose loads by itself, with
  the worktree's project name, its rebased ports and the dump mount, so a bare
  `up` before the first start still restores the snapshot. A project that has
  an override of its own keeps it, and wtm says a bare compose is not covered
  there, as it does when `.env` sets `COMPOSE_PROJECT_NAME` or `COMPOSE_FILE`,
  which compose puts ahead of any compose file. Variables read in `environment:` still come from `.env` on a bare
  call: `wtm run` and `wtm env` hand compose this worktree's values.
- `create --no-start` allocates the index and writes the compose files, as
  `adopt --no-start` already did. Until the first start, `wtm run` set neither
  `COMPOSE_PROJECT_NAME` nor `COMPOSE_FILE`, without a word, and a
  `wtm run <branch> -- docker compose up -d` went for the main stack. `wtm run`
  now warns when no index is recorded.

## [0.20.0] - 2026-09-28

### Added

- A service can state the address it is reached through in a `wtm.url` label,
  where `{{port SERVICE:PORT}}` stands for the worktree's host port: a host
  name routed by a reverse proxy publishes no port, so the port list never
  showed it. `start` and `wtm ports` print it as `<service>/url`, read from
  `docker compose config` so the compose variables resolve as they do for the
  stack. A project without the label costs no extra docker call.

### Fixed

- A worktree whose `.env` is versioned gets its port variables everywhere
  compose reads them, not only in `ports:`. The generated compose file rebased
  the published ports, but `.env` was left alone and carried none, so
  `environment: API_URL: http://localhost:${API_PORT}` still pointed the
  application at the main stack's port. wtm now passes the variables in the
  environment of `up`, `exec`, `run` and every compose call it makes, which
  compose prefers to `.env` when interpolating. Commands started by `wtm run`
  see them too.

## [0.19.0] - 2026-09-25

### Added

- `wtm ports <branch>` prints the addresses of a worktree's stack, the lines
  `start` prints, for a process handed a stack it did not start.

## [0.18.0] - 2026-09-24

### Changed

- The `wtm project create` and `wtm project edit` questions are grouped under
  headings, and the ones that assumed knowing wtm (the migrations pathspec, the
  services besides the database, the environment of the migration) say what
  they are for, with a `DATABASE_URL` example next to `DB_NAME`.
- The walk ends on a summary of what the answers change, written only once
  confirmed. An edit that changes nothing says so without asking. `create`
  then prints the next commands: `backup refresh` when the backup is on, and
  `create <branch>`.
- The database service offered by default is the one running a database image,
  where it used to be `db` even for a compose file that has none.
- The database and migration service questions list the compose services to
  pick from, the database left out of the second, and flag a name that is none
  of them. Typing it again keeps it, for a service declared in a file wtm does
  not read.
- The questions offer what the project already says: the repository the
  command runs in, its local branches, the `POSTGRES_USER` of the database
  service, the one service built from the repository, the migration command of
  the framework found at the root (Django, Symfony, Laravel, Rails, Prisma,
  Alembic), and the database variables the service's compose environment sets,
  the name replaced by `{{database}}`.
- The database user is only asked for postgres: mysql, mariadb and mongodb
  connect as root and never read it. The services besides the database are
  only asked about when the migration service depends on others, named then.
- The migrations pathspec is checked against the files git tracks, and one
  matching none is flagged: no commit would ever touch it, so the dump would
  read as up to date forever. Typing it again keeps it. The question also says
  what to give for a schema synced from the code, e.g. `src/Entity/*`.
- The `.git-container` question is asked only when a compose volume mounts
  `.git` or `.git-container`, or to turn the setting off.

### Fixed

- A yes/no question answered with anything but `y`, `yes`, `n` or `no` is asked
  again. `oui` used to read as no.

## [0.17.1] - 2026-09-24

### Security

- The backups directory is reset to `0700` whenever wtm writes into it. The
  dumps are `0644` so the database container can read them as its own user,
  which leaves that directory as all that keeps them from other accounts, and
  older installs had it `0755`: every account on a shared Mac could read them.
  SECURITY.md said `0600`, and now says what the code does. A root moved with
  `WTM_BACKUPS_DIR` is tightened the same way, and a create fails if wtm cannot.
- A branch or base name starting with `-` is refused. git accepts such a
  refname, and one named `--upload-pack=<cmd>` handed to `git fetch` runs
  `<cmd>` against a local remote; a teammate's branch reaches the base through
  `create --from-here`. A bare `-` as the base, which git read as the previous
  branch, is refused with them. So is a branch carrying a character git never
  allows in one (`: ~ ^ ? * [ \` or a space): `+main:victim` reached `git fetch`
  as a refspec and force-reset `victim` to the remote's `main`.
- `wtm project edit` and the stepper print env keys, never their values: a
  `DATABASE_URL` carries its password, and agents run wtm with transcripts on.
- `wtm doctor` reads at most 64 KiB from the module proxy and prints the
  published version only when it is a bare `vX.Y.Z`, so an answer that is not
  the proxy's cannot write escape codes to the terminal.

### Fixed

- `wtm exec` and `wtm run` refuse a second branch before their `--`: `wtm exec
  myapp feat/a extra -- ls` ran on `feat/a` without a word about `extra`.

## [0.17.0] - 2026-09-23

### Added

- `wtm project profiles [project]` lists each profile with the services it
  names, those its `depends_on` brings up on top, and those it leaves out. The
  agents a machine runs never picked a profile: the names alone say nothing,
  and the list in `config.json` lies by omission, a profile naming `backend`
  also starting the mail catcher and object storage `backend` depends on.
- `--profile-description NAME=text` on `project create` and `project edit`
  says when to pick a profile, which its services do not. Repeatable, it
  replaces the whole set like `--env`, and lands under `profile_descriptions`.

### Fixed

- A `create`, `adopt` or `start` under `--profile` listed the addresses of
  every service in the compose file, the ones the profile left down included:
  five ports nothing answered on, measured on an eleven-service stack. Only
  what the profile started, `depends_on` included, is listed now.

## [0.16.0] - 2026-09-22

### Added

- `wtm project create` and `wtm project edit` take `--profile-set
  light=db,backend`, repeatable and replacing the whole set. `profiles` shipped
  in 0.15.0 readable by everything and writable by nothing: the completion
  offered the names, the error message sent you to edit `config.json` by hand.
  A test now walks the registry's fields and fails on any setting without a
  flag, bar the three it names as deliberately absent.

## [0.15.0] - 2026-09-21

### Added

- `--profile` starts a named subset of a project's compose services, declared
  once under `profiles` in the registry and completed by the shell. A worktree
  rarely needs the whole stack: measured on a Django project, dropping the
  admin UI, a kubectl sidecar and the periodic-task worker took a stack from
  1510 MiB to 969, which on an 8 GB Docker VM is the difference between five
  worktrees in parallel and eight. It buys no time, the containers starting in
  parallel: ~1 second out of 10.
  Nothing to do with compose's own profiles, which live in the project's
  compose file and state a choice the team made once; these live in the
  registry and state one a worktree makes. Deliberately not remembered: no flag
  means the whole stack, as it always has. An unknown name fails before
  anything starts, naming what the project offers, since bringing up everything
  in silence is the one outcome worth refusing.
  Narrowing is not retroactive. `compose up -d <services>` is additive, so
  starting again with a wider profile brings up what was missing and leaves the
  rest running, which is how a service a profile forgot is added; taking one
  away needs a `wtm stop` first, and a service with a `build:` section is
  recreated by the `--build` every start passes, so widening restarts the
  application containers that were already up.

- `start_dependencies` (`--start-dependencies`) brings up what the application
  service declares in `depends_on` while the backup refreshes. The refresh runs
  its throwaway container with `--no-deps`, which is right for a migration: it
  talks to the database and nothing else. A `migrate_command` that also seeds
  does not — one measured on a real project needed object storage and died on
  `Object storage is unreachable, cannot seed file-backed data`, taking the
  whole refresh with it. Off by default, so no project changes behaviour.
  Whatever the refresh started goes back down with it: the cleanup used to know
  the database alone, and would have left the linked services holding memory.

### Removed

- The note a fresh stack printed to say its database held no seed data yet.
  It fired on a dump, an empty `post_create` and a brand-new volume — which is
  also exactly what a project whose `migrate_command` seeds the dump looks
  like, and nothing tells the two apart. On such a project the note was not
  only wrong but harmful: following it replays a seeder that is often not
  idempotent, over rows that are already there.

### Fixed

- A branch switched inside a worktree no longer costs that worktree its stack.
  `git switch` takes the old name out of `git worktree list` while the
  containers keep carrying it, so the branch read as a worktree that vanished —
  and `wtm create` releases those on every run, with `down --volumes`. Creating
  an unrelated worktree therefore deleted a colleague's database, silently, as
  a side effect. Two guards, since either alone leaves a hole. The sweep a
  create runs on its own refuses to take down a stack that still has running
  containers, nobody having named that branch; a removal somebody typed, or one
  `wtm clean` listed and had confirmed, still sweeps a leftover whose stack was
  left up, which is what it is for. And the worktree's path is now recorded next
  to its index, so `wtm doctor` tells a switched branch from a worktree that
  really left instead of reporting both as stale. A drifted worktree is still
  addressed by its recorded branch; re-keying it to the new one is left for
  later.
- `backup refresh` builds the image of its throwaway container (`compose run
  --build`) instead of taking whatever the cache held. It writes the dump every
  worktree then restores, so a Dockerfile or a system dependency that had moved
  since the last build was migrated around in silence — and a dump that is
  quietly wrong is worse than a refresh that fails. `deps_command` only ever
  covered the application's own dependencies, and `start` was already immune,
  passing `--build` to `compose up`.

## [0.14.1] - 2026-09-17

### Fixed

- `wtm exec` names the compose files of the worktree it addresses, instead of
  following the `COMPOSE_FILE` of the session it was called from. `wtm run`
  exports that variable so a project's own scripts reach the right stack, and
  what runs inside such a session calls wtm again; compose reads it ahead of
  the directory a command runs from, so an exec typed there reached the files
  of the worktree the session had been opened on, down to one removed weeks
  before. `start` was immune, passing `-f` already, which is what made the
  failure look like a stale path held somewhere in wtm. The `post_create`,
  `--exec` and readiness calls of a create had the same hole.

## [0.14.0] - 2026-09-10

### Added

- `wtm list` names the worktrees left to adopt, marked `adoptable`, instead of
  answering `no worktree for <project>` while a dozen sat there. It listed the
  ones wtm created plus the adopted ones, so the only way to name a worktree
  for `wtm adopt` was to remember its branch: an agent bringing in the second
  worktree of its session, or bringing back one whose adoption was released to
  free a machine, had nothing to read. `--all` counts them out, having no verb
  for a worktree that holds no index.

## [0.13.1] - 2026-09-04

### Fixed

- `wtm clean` accounts for the two findings it declines: the directories git no
  longer lists, and the anonymous volumes. Reporting one of them in `wtm doctor`
  and answering "nothing to clean" one command later read as a disagreement
  between the two verbs, where in fact clean leaves them alone on purpose. It
  still does, since nothing can say whether such a directory holds uncommitted
  work and `-y` would delete it unattended, but it now says so and repeats the
  command that settles each one.

## [0.13.0] - 2026-09-04

### Added

- `wtm doctor` reports the stacks of worktrees that no longer exist, and
  `wtm clean` takes them down. A container's only trace of its stack is a
  compose label, and both commands read names alone: `docker volume ls` and
  `docker images`. So the one leftover still holding RAM and ports was the one
  nothing mentioned, while the index allocator, which does read labels, refused
  its index without saying who held it. `clean` takes the stacks down before
  dropping volumes by name, since a volume a container still mounts refuses to
  go.
- `wtm doctor` names the worktrees the registry holds no index for. One of them
  switches off the stack, volume and image reports for its whole project, since
  a stack of theirs cannot be told from one a removed worktree left, and that
  used to happen without a word: doctor answered "nothing left behind" where it
  meant "cannot tell". A project with no compose file starts no stack, so its
  worktrees are not counted.
- `wtm doctor` reports the worktree directories still on disk that git no
  longer lists, left by a pruned administrative directory. Every other command
  reads `git worktree list`, so nothing could see them, and `wtm create` still
  refused their branch. `wtm clean` leaves them alone: their git metadata is
  gone, so nothing can say whether they hold uncommitted work.

### Fixed

- `wtm remove` deletes a directory git no longer lists, with `--force`. Between
  a `create` that refused the branch because the destination existed and a
  `remove` that answered no such worktree, such a branch could not be recreated
  at all without an `rm -rf` by hand. Only a directory the scan above found is
  touched: a live worktree whose branch was renamed keeps git's own answer.

## [0.12.0] - 2026-09-03

### Changed

- `wtm create` releases the indices of worktrees that left outside wtm before
  allocating its own. A worktree removed by another tool keeps its recorded
  index, the allocator skips it, and every one of them pushes the new worktree
  an index further out, onto ports its neighbours never used. `wtm clean`
  already covered that, but it has to be remembered; a create is the moment the
  leftover costs something. Only indices no worktree stands behind are touched,
  and a failure warns without failing the create.

## [0.11.0] - 2026-09-02

### Added

- `wtm clean` drops what `wtm doctor` reports as left behind: the recorded
  indices no worktree stands behind, and the volumes and images of worktrees
  that no longer exist. Without an argument it covers every registered project,
  as `doctor` does; with one it covers that project alone. It lists what it
  found and asks once, and `-y` answers for a script.
  Indices are released first, since releasing one takes down the stack left at
  that index and sweeps whatever carries its label. Docker is scanned again
  before anything is dropped by name, so nothing is asked for twice and a
  cleanup that went through is never reported as failed.
  Port clashes are left out, being a configuration matter rather than a
  leftover, and so are the anonymous volumes and the build cache, which belong
  to no project. `doctor` now ends its findings by naming the verb that covers
  them, which was otherwise one command line per finding to copy by hand.

## [0.10.0] - 2026-09-02

### Added

- `wtm adopt` takes a worktree wtm did not create, a `claude --worktree` one
  under `.claude/worktrees` or any `git worktree add`, and gives it what a
  created worktree gets: a stable index, remapped ports, provisioned `.env`
  files and compose overrides, the restored dump and its stack. Every other
  command addresses it like any other worktree afterwards. Without an argument
  it adopts the worktree of the current directory, which is where somebody
  already stands when they want one.
  `wtm adopt --as <branch>` renames the branch on the way in, which
  `claude --worktree` names for itself. Adopting is the moment for it: the
  branch is part of the compose project name, so a rename once a stack exists
  orphans the stack that name addressed.
  `--no-start`, `--no-post-create`, `--run` and `--exec` behave exactly as they
  do on a create, declared once for the two verbs: only how the worktree
  appears differs, never what happens to it next. An adoption records its index
  even with `--no-start`, or no later command could see the worktree.
  The worktree never moves: an agent is usually working in it, and a rename to
  satisfy a naming convention is not worth pulling the directory out from under
  it. For the same reason `wtm remove` on an adopted worktree stops at the
  stack, the volumes and the images, takes wtm's own files back out of the
  checkout, and leaves the checkout where it found it.

- `wtm create --from-here` cuts from the branch of the current directory
  instead of the project's base. The base is resolved with `-C` on the main
  repository, so from a worktree on `feat/a` a create started from `develop`
  and never from `feat/a`, which is the wrong default for anyone living in
  worktrees. The flag resolves the branch where the command was typed and
  passes it by name. It refuses alongside a positional base, and on a branch
  that already exists, since the base is ignored there.
- The base position of `wtm create` completes, which it never did: the local
  branches, plus the remote ones no local branch stands for.
- A create says when the local base it cuts from trails its remote, and leaves
  the cut where it is. Only the branch being created was ever fetched, so a
  worktree could start from a ref weeks old without a word. Starting from the
  tracking ref instead was rejected: it moves the starting point, and unpushed
  commits on the base would silently be left out.

### Fixed
- A worktree no longer comes up on an empty database on a native docker. The
  dump and the directory holding it were written 0700 and 0600, and the
  `docker-entrypoint-initdb.d` script that restores them runs as the database
  image's own user, never as root: on Linux it could not read the mount, took
  the "no dump" branch and started an empty database without a word. Only that
  directory is relaxed to 0755, the dump to 0644; the backups root stays 0700,
  so no other user of the machine gains a way in. The script now tells a
  missing dump from an unreadable one and fails loudly on the second, rather
  than leaving a worktree that looks fine and holds nothing. A Docker Desktop
  or OrbStack machine never saw this: their file sharing remaps ownership.

- `wtm backup refresh` cleans up after itself, and never takes the developer's
  data with it. It only ever started what was missing and then left it running:
  a refresh on a stack nothing of which was up ended with a database container
  nobody asked for, counted by `doctor` as a running stack. It now takes back
  down what it started — the container it created, its anonymous volumes and
  the network — while a named volume the compose file declares is never
  touched, since a stack that is merely down keeps its data there. A database
  that already existed stopped is stopped again, never removed, and a refresh
  that fails cleans up the same way rather than leaving a created container
  behind.
  The first refresh on a brand-new postgres volume no longer races the image's
  own start either. Its entrypoint runs a temporary server on the unix socket
  while it initialises the data directory, then restarts for good; `pg_isready`
  over that socket said ready in between, and the migration launched then died
  with "database system is shutting down". The probe now goes over TCP, which
  only the final server answers, as the mysql probe already did in its own way.
- Two worktrees of one project no longer land on the same host port, and
  `wtm doctor` reports the case before docker does. With the default stride of
  1, a project publishing `db` on 5432 and `db_test` on 5433 had index 1 put
  `db_test` on 26434 and index 2 put `db` there too, so the second stack failed
  on a docker bind error. The allocator now steps over an index whose ports a
  recorded worktree already publishes, including the index a plain create takes
  from its git position, and says which port and which neighbour made it skip.
  `doctor` reports such a clash between worktrees of one project, with the
  `portStride` remedy: it only ever looked between projects, so a clash inside
  one, the very case that happens with `db` and `db_test` one port apart, went
  unreported until docker refused the second stack. The stride itself does not
  move: it is what keeps every existing worktree on the ports its `.env`
  carries.
- `wtm remove` takes the stack's anonymous volumes down with it, and `doctor`
  counts those no container mounts, with the line that drops them. A
  project that names no volume leaves its database image an anonymous one,
  which carries no compose label, so neither the removal nor `doctor` ever saw
  it and every stop/start pair leaked one more. `stop` still keeps volumes,
  named or not.
- `wtm doctor` lists the recorded indices no worktree stands behind, a removal
  made outside `wtm remove` or before it released indices. Each one pushes
  every new worktree one index further out, and since `adopt` keys on recorded
  indices, a `claude --worktree` checked out on such a branch read as adopted
  without anyone adopting it. `wtm remove <branch>` now releases such an index,
  taking down whatever stack was left at it.
- A command wtm could not even start no longer claims to have exited 0. The
  exit code is read from the process, and a lookup failure never made one, so
  `docker` missing from `$PATH` was reported as a success code next to the
  word "failed". Such a failure now names the binary rather than an exit
  status, and a missing `docker` says where the CLI comes from: on macOS it is
  a symlink into an application bundle, so it disappears while OrbStack or
  Docker Desktop is being installed or moved.
- The memory warning no longer sends the reader to Docker Desktop's RAM
  setting. Every VM-backed engine holds a budget of its own, under another name
  and in another place, so an OrbStack or Colima user was pointed at an
  application they do not run. The line names the limit rather than the
  product.
- A port docker refuses to bind is followed by the container that publishes it,
  read from `docker ps`: docker's own message names the port and nobody else.
  And a command whose output streamed to the terminal no longer has that whole
  output repeated in its error: the last line, the diagnosis, is kept.
- A SQLite project no longer hears that its database "was restored from the
  dump" on every start: its file is copied once and kept, and the note was
  false each time it printed.
- `wtm project edit --env` no longer ignores a renamed variable whose value is
  empty: two env maps of the same size differing only by such a key read as
  equal.

## [0.9.1] - 2026-08-28

### Fixed

- `wtm doctor` tells a build installed from a commit that a release is out.
  `go install ...@main`, or `@latest` on an untagged commit, stamps the
  pseudo-version the toolchain derives from that commit, and splitting it on
  dots yielded four fields where three were expected: the build was not
  comparable at all, so the check stayed silent whatever was published. The
  pre-release suffix is read now, and semver's rule applied, so such a build is
  also told when the tag it precedes appears.

## [0.9.0] - 2026-08-28

### Added

- `wtm create --run` and `wtm create --exec` play a command once the worktree
  is ready, saving the `wtm run` or `wtm exec` that followed every create:
  `--run` on your machine from the worktree directory, with the compose
  environment pointing at this worktree's stack, `--exec` inside the
  application container. Both are shell lines, as `post_create` already is, so
  the two can be combined on one line: `--exec` runs first, after the project's
  `post_create` and whether or not `--no-post-create` skipped it, and `--run`
  last, since it is the one taking the terminal. The wait on the application
  service now serves either command, so an `--exec` on a project without a
  `post_create` no longer reaches a cold container. A failure is a warning
  naming the line that replays it, never a failed creation. `--exec` with
  `--no-start` is refused up front rather than discovered at the end. Neither
  flag is persisted: nothing in a repository can hand wtm a command to play.

### Fixed

- The wait a new worktree grants each service is measured against the clock and
  no longer counted in attempts. Each probe is a `docker compose exec` costing
  real time, which the count ignored, so both the elapsed time reported and the
  bound itself came out shorter than what the wait actually held: on a machine
  busy booting nine services, a reminder announcing `2m0s` had been waiting for
  4m18s, and the ten minutes an application service gets ran past twenty.
  `ready_timeout` now means what it says for that service, and a reminder every
  thirty seconds is thirty seconds of elapsed time rather than thirty probes.
  The database wait shares that clock. Turning the bound back into a count of
  attempts there floored to zero whenever the interval outlasted the timeout,
  which skipped the wait altogether and left `post_create` playing against a
  database still restoring. `execx.WaitFor` keeps its attempt count for
  `backup`, whose callers configure it that way on purpose.
- The warning naming what a create could not play says how to fix it for good:
  both `post_create` and `--exec` run in the application service, so the answer
  is `project edit --app-service`, not the per-command `wtm exec --service` it
  used to point at, which `create` does not even accept.
- The memory warning before a stack starts counts what the whole machine uses
  when docker shares it, instead of the containers alone. It was written for
  Docker Desktop, where the containers own a VM's budget and their sum is the
  pressure. A native Linux docker has no VM: `docker info` then reports the
  machine's own RAM, which the user's session, browser and editor are already
  eating, and none of that was counted. So the threshold was reached long after
  the machine had started to thrash, and the advice it would have given
  (`increase Docker Desktop's RAM`) does not exist there. A colleague's Ubuntu
  machine froze on its third worktree without wtm ever saying a word. The two
  cases are told apart by whether the daemon reports the same total as the local
  `/proc/meminfo`: one kernel for both means one pool of RAM. A VM, on any host,
  and a remote daemon both report a total of their own and keep the previous
  measure. `wtm doctor` names whose memory it is reporting, and the per-stack
  estimate still comes from the containers alone, since that is what a
  `wtm stop` can actually give back.
- A create or a start reaching that warning now asks a person whether to go
  ahead, instead of only saying so and starting nine containers anyway. The
  warning scrolled past among compose's own output, which is how a colleague's
  machine froze on its third worktree. Answering no leaves the worktree and its
  files, the state `--no-start` produces, and names both the `wtm start` that
  brings the stack up once there is room and the lines that play the project's
  `post_create` and this create's `--exec`: that path never reaches them, and
  `wtm start` does not replay a seed. Nobody is asked unless stdin is a terminal:
  wtm exists for parallel agents, and the estimate behind the warning is an
  average over the running stacks, which predicts neither a light stack nor a
  heavy one. Refusing a create over it, or hanging on a question nobody reads,
  would both be worse than the warning it replaces. `golang.org/x/term` is a
  new direct dependency for that one check: a file mode cannot tell a terminal
  from `/dev/null`, so `wtm create < /dev/null` would have been asked and
  answered no. `--ignore-memory` answers in advance on both commands, for the
  one case the terminal check cannot cover: an automation that allocated a
  terminal with nobody behind it. It is named after what it overrides and has
  no shorthand on purpose, where `remove --all` takes a plain `-y`: there the
  question answers an intent the command already states, here it is one the
  tool raises, and a habitual `-y` is how a caller ends up agreeing to
  something it never read. The question names the flag, since a hang leaves
  nothing else in the log.
- `wtm backup list` no longer panics on a dump of a tebibyte or more.
  `humanSize` let its exponent reach 3 and then indexed a string of three
  letters. `cmd/wtm` also carries a second byte formatter, `dockermem.Human`,
  which never had the bug.
- `wtm doctor` matches the volume and image names compose actually builds. It
  looked for `<directory>-wt-`, raw, while compose sanitises the project name,
  so a repository in a directory named `MyApp` or `Front_Office` had every
  orphan reported as none at all: neither the volumes squatting the indices a
  new worktree steps over, nor the images of several GB. `stack.WorktreePrefix`
  answers that question now, next to the `ProjectName` it has to agree with.
- `wtm doctor` claims no orphan at all while one of a project's worktrees has
  no recorded index. Such a worktree, created before indices were recorded or
  started while docker was unreachable, cannot be turned into the compose
  project name that would claim its volumes, so it looked orphan. doctor prints
  `docker volume rm` lines, and a wrong guess there costs a running worktree
  its database.
- `create --run` and `--exec` refuse a value that is really a flag. pflag takes
  whatever follows a long flag as its value, `--` and another flag included, so
  a caller reaching for the argv form of `wtm exec` wrote `--exec --no-start`
  and got neither: the shell line held `--no-start`, the flag stayed unset, and
  the guard that refuses those two together never fired. The refusal names the
  quoted form, and comes before the positionals are counted.
- Resolving a worktree's index asks docker under a deadline. `wtm list` has
  bounded the same question since it existed, so a wedged daemon leaves a `-`
  in its STATUS column; resolution had no bound, so it hung `create`, `stop`,
  `remove` and `exec` with nothing on screen. Failing to answer already
  degrades to the registry. `execx.Fake` records whether a call was bounded,
  which is what lets a test hold that, here and for the listing.
- A worktree of a project whose `.env` is versioned gets its ports isolated.
  Writing the port block into a tracked `.env` would dirty the worktree on
  every start, so the generated compose file carries them instead, and it only
  ever restated the ports published as literals: a project parametrising all of
  its ports, which is the ordinary shape, had nothing written anywhere while a
  note said the ports were covered. Its worktrees came up on the main stack's
  ports. The file now restates every service in that case, which `ports:
  !override` makes safe, since it replaces the list rather than appending to it.
  Found by a test written for the port block itself: the fake answered every
  `git ls-files` successfully, so git looked like it versioned `.env` in every
  test of the package, and the branch that writes the ports was the one never
  taken.
- `wtm backup remove` asks before deleting a dump, and takes `-y` for a script,
  as `project remove` already did for the very same file. Called without an
  argument it takes the current directory's project, so from the wrong
  directory it silently threw away the migration history the tool exists not to
  replay; only `backup refresh` brings it back. It also completes project names
  now, where it was the one command with a project argument falling back to
  cobra's file completion.
- A mistyped project name is no longer taken for a branch. `wtm stop myap
  feat/x` read `myap` as the branch and dropped `feat/x`, then complained that
  no such worktree existed while listing the one that had been asked for. Every
  command naming a single branch refuses a leftover argument now, before it even
  looks the repository up, since the mistake is the name and not the directory.
  `create`, which does take `<branch> [base]`, keeps its own form and names
  `wtm project list` in the refusal.

### Removed

- Dead code an audit found, none of which staticcheck can see: it counts every
  exported identifier as used, and says nothing about a field written and never
  read. `compose.Ports` lost its only caller when ports began being isolated
  whatever the compose file declares, and its doc still stated the constraint
  that change lifted; the test keeping it compiled was holding an abandoned
  concept, not a behaviour. `Meta.GeneratedBy` was filled from `os/user` on
  every refresh, persisted, and read by no one but a test. `Cmd.Stdin` was
  never set, `OSRunner.Stdout` and `Stderr` never either, which made the
  `w != nil` branch of the helper reading them unreachable. `Manager.WaitInterval`
  had no writer, so the guard below it was always true and only
  `MaxWaitAttempts`, the tests' hook, decided anything.
- `Config.Save` is unexported. `WithLock` exists so that nothing writes the
  registry outside the lock, and exporting the write opened the door it holds
  shut. Nothing outside the package called it.
- A depth check in the `.env` walk that could not be true: the directories above
  it are pruned one level earlier, so a file reaching it is always in range. Its
  constant referred to a script of the tool wtm replaced, absent from this
  repository, which left a reader nothing to verify.
- Four comments credited `wtc` with work wtm does itself, on the compose project
  name, the `down` that keeps volumes, and the index a start derives. The
  deliberate references stay: the port formula, the `.env` markers and the
  `.wtcrc.json` it still reads are conventions kept identical on purpose.
- The generated snapshot override takes the restore script's name from
  `backup.RestoreScriptName` instead of restating it. The constant is exported
  for exactly that, and the file writing the script already used it fifteen
  lines above.

## [0.8.0] - 2026-08-28

### Added

- `wtm create --no-post-create` starts the stack without playing the project's
  `post_create`. A worktree opened to read a branch or reproduce something does
  not need the seed, and the wait on the application service is most of what
  such a create spends its time on. The skipped command is printed as a `wtm
  exec` line, so seeding it after the fact is a paste away.
- `wtm stop --all` and `wtm remove --all` act on every worktree of the project,
  named or current, instead of one branch. A failure never stops the walk: the
  worktrees after a locked or dirty one are handled all the same, and the
  failures are reported together at the end rather than as they happen, since
  each worktree pours its own docker output over the terminal. The command
  still exits non-zero, naming which ones and why. `remove --all` lists what it
  is about to take and asks once, `-y` answering for a script.

## [0.7.0] - 2026-08-27

### Added

- `ready_timeout` and `ready_interval` (`--ready-timeout`, `--ready-interval`)
  bound the wait a new worktree grants each service before `post_create` runs.
  Durations, as in `--ready-timeout 2m --ready-interval 10s`. The built-in
  bounds are unchanged when they are unset: a minute for the database, ten for
  the application, asked every second. A malformed duration is refused by the
  flag rather than discovered halfway through a `create`, and the stepper does
  not ask, since registering a project should not have to answer for a setting
  this rare.

### Changed

- `wtm project create` asks for the name instead of refusing the call, offering
  the directory's own as the default answer. It was the one thing the stepper
  did not ask for, being the key of the registry rather than a field of the
  project, so a bare `wtm project create` failed where every other missing
  setting led to a question. The name is still validated before anything is
  registered, a directory whose name would not do as a project name is not
  offered, and `--no-input` says what to pass rather than waiting on a stdin
  nobody will type into.

### Fixed

- A command called without its arguments says what is missing and shows a call
  that works, instead of counting what it received: `wtm project create` answered
  `accepts 1 arg(s), received 0`, which names neither the project nor the form of
  the command. Ten commands were doing it. A test walks the command tree, so one
  added later cannot go back to counting.
- `post_create` waits for the application service to report itself healthy, and
  no longer for the database alone. A stack that installs its dependencies from
  its `command:` (`poetry install`, `npm ci`) has a container docker calls
  started well before it can run a management command, so the seed died on
  `ModuleNotFoundError: No module named 'django'` while the install was still
  running. A service that declares no `healthcheck:` is waited on by its first
  published port instead, read through `/proc/net/tcp` in the container's own
  network namespace: the host side of a published port accepts a connection long
  before anything listens behind it, so it proves nothing. Only a service with
  neither, a queue worker for instance, leaves nothing to wait for: there the
  command runs as it did before and a warning names what is missing.
- A `create` that seeds no longer buries the addresses of the stack: the seed's
  output can be hundreds of lines, so the list is printed again once the command
  is done. And a wait that holds says so every thirty seconds, with the time
  elapsed, instead of leaving a single line at the top of several minutes of
  silence.
- Commands printed in a failure message are quoted the way a shell takes them
  back. A `post_create` chaining two commands with `&&` was reported as
  `sh -c python manage.py seed && python manage.py users`, which reads as a
  quoting bug that is not there, and its `wtm exec` replay line pasted bare left
  the tail of the chain to the user's own shell instead of the container. The
  replay now names `sh -c` explicitly, since that is how the command is played.

## [0.6.0] - 2026-08-27

### Added

- `migrations_path` (`--migrations-path`) is now asked for by the stepper and
  settable by flag. It decides whether `backup list` and `create` report a dump
  as stale, and its default pathspec matches Django, Prisma and MikroORM alone:
  a Rails project (`db/migrate/*`) or a Flyway one had its dump called up to
  date forever, since no commit ever touches `*migrations/*` there. Editing
  `config.json` by hand was the only way in. The answer is recorded only when it
  differs from the default, so an edit of a project registered earlier does not
  report a change it did not make.

### Fixed

- The stepper no longer pins `base_branch` on a project that inherits it. It
  offered the inherited branch as the default answer and wrote it straight back,
  so every project registered through the questions ended up with its own
  `base_branch` and `default_base_branch` applied to nobody. An empty answer now
  records nothing, and the prompt says what is being inherited
  (`base branch [inherited: main]`).

## [0.5.0] - 2026-08-25

### Added

- `post_create` (`--post-create`) is the command a project plays in its
  application service once a new worktree's stack answers. The dump carries what
  the migrations create and never seed data, so a fresh worktree came up migrated
  and empty and every developer seeded it by hand, usually by reaching for the
  project's own reset script: on a real project that script drops the schema and migrates
  again, which throws away the restored dump and pays for the migrations wtm
  exists to skip. The database is waited for with the probe `backup refresh`
  already used, extracted as `execx.WaitFor`. A failure is a warning naming the
  `wtm exec` line that replays it: the worktree exists and works, and losing it
  over a seed would be the worse outcome. The note telling you to seed by hand no
  longer prints when a `post_create` is about to do it.

- `wtm doctor` opens on the version of the running binary, and says when a newer
  one is published. The number comes from the Go module proxy, which answers
  what `go install ...@latest` would resolve and needs no token, where the
  GitHub API rate-limits anonymous callers. A `wtm upgrade` command was the
  other option and was dropped: it would have been a wrapper around one
  `go install` line, and knowing one is behind is the part nothing provided.
  The check follows the rule that made this idea unacceptable when it was first
  raised: a read command never blocks on the network, so it has a two second
  budget, degrades to silence on a timeout, an unreachable proxy or an answer it
  cannot read, and says nothing about a build made from a working copy.

### Fixed

- `wtm run` sets `COMPOSE_PROJECT_NAME` and `COMPOSE_FILE`, so a script of the
  project calling `docker compose` reaches the worktree's stack. It used to
  reach a project named after the directory it ran from, which exists nowhere:
  `docker compose exec` found no container, and `docker compose up` created a
  third stack on the project's default ports, colliding with the main one. The
  file list matters as much as the name, since `.wtm-ports.yaml` and
  `.wtm-snapshot.yaml` are not named `override` and compose loads neither on its
  own. The index is read from the registry, not resolved: `wtm run` stays on the
  host and keeps working with docker stopped.
- The README called the same placeholder `my-project` under `project create` and
  `my-app` everywhere else, which read as two different things.

## [0.4.8] - 2026-08-25

### Fixed

- `wtm remove` drops the images compose built for the stack, which nothing ever
  did: `docker compose down` keeps them exactly as it keeps volumes, and every
  worktree builds its own copy of every service image under its own project
  name. One machine had 138 of them for 35 worktrees long removed, and dropping
  them freed 12 GB, the rest of their weight being layers the live images share.
  Only what compose labelled with the stack's project goes: a pulled image
  carries no such label, so the `postgres` the main stack also runs cannot be
  caught.
- `wtm doctor` reports those images for the worktrees that no longer exist, next
  to the volumes it already reported, and the size of the build cache. The cache
  is only ever reported: buildkit attributes none of it to a project, so nothing
  but the developer can decide it is expendable.

## [0.4.7] - 2026-08-24

### Fixed

- A worktree whose HEAD was detached, by a `git checkout <rev>` made inside it,
  is no longer a listing with an empty `BRANCH`, no index and no way back: git
  names no branch for it, and every command looks a worktree up by branch. The
  branch is now read off the path, which wtm alone chose as
  `<repo>/.worktrees/<branch>`, so the index, the status and `wtm up|stop|remove
  <branch>` work again, `wtm list` shows `<branch> (detached <rev>)`, and the
  commands that act on the worktree say what runs there before doing so.

## [0.4.6] - 2026-08-24

### Fixed

- `wtm list` and the completion no longer show worktrees wtm did not create, and
  `wtm project remove` is no longer trapped by one. Only `<repo>/.worktrees/`
  holds what every command needs (a stable index, a provisioned `.env`, a
  stack), so a `claude -w` worktree under `.claude/worktrees` was listed with a
  `down` status for a stack that never existed, and since 0.4.5 it also blocked
  the removal of the registry entry while demanding a `wtm remove` that could do
  nothing for it. Those worktrees now belong to whatever created them.
- `wtm remove` can remove a locked worktree, which it never could: git refuses
  one even with a single `--force`, and overriding a lock takes `remove -f -f`.
  The lock is read from the listing and checked before anything is taken down,
  alongside the tracked changes: without `--force` the removal is refused,
  naming the lock holder and leaving the stack up, and with it the second
  `--force` goes through.

## [0.4.5] - 2026-08-23

### Changed

- `wtm project remove` refuses while the project still has worktrees, listing
  them. The order matters and used to be silent: every worktree command needs
  the registry entry, so once it is gone those worktrees can only be removed by
  editing `config.json` by hand, and the port offset the removal frees is handed
  to the next registered project, whose stacks would then fight their ports. A
  directory git cannot answer for does not block, since nothing could be
  verified and the entry would be trapped.

## [0.4.4] - 2026-08-23

### Fixed

- `wtm doctor` no longer reports a database engine for a project that has no
  database: the backup settings default to postgres whether or not a dump is
  enabled, so every project without one was listed as running postgres. Those
  now read `-`, like the other columns with nothing to show.
- `wtm doctor`'s own description no longer mentions resolving `wtc`, a
  dependency dropped several versions ago. It says what the command actually
  reports: the configuration, the Docker VM, and what removed worktrees left
  behind.

### Changed

- Comments that restated the code are gone, and the convention that keeps them
  out is written down in `CLAUDE.md`: a comment carries an external
  constraint, a decision, a contract the signature hides or a specificity, in
  three lines at most. No behaviour changed.

## [0.4.3] - 2026-08-23

Everything here came out of running the whole lifecycle against real projects
rather than the test suite: seven behaviours that only show once a migration,
a dev server or a second project is involved.

### Fixed

- A refresh no longer publishes a dump of a throwaway database the migrations
  never reached. The `{{database}}` mechanism only works if the app honours the
  variable it is mapped to; when it does not, the migrations run against the
  project's own database and the throwaway one stays empty. That empty dump
  used to be announced as a success and brought every worktree up on an empty
  database, discovered at the first start. The count is a safety net, not a
  gate: only a database that reads as empty fails, a probe wtm cannot run or
  cannot parse is a warning.
- Removing a backup drops its directory again. Beside the dump, wtm keeps the
  refresh lock and, once a worktree has started, the restore script; the
  0.4.2 fix only accounted for the lock, so the directory survived holding the
  script. Anything in there that is not wtm's own still keeps it, as before.
- Registering a directory that is not a git repository is refused on the spot.
  It used to be accepted, then failed a refresh at its very last step, after
  the image was built and the database dumped.
- A refresh whose metadata cannot be written is no longer a failed refresh.
  The dump is already published and usable; the metadata only feeds the
  "how far behind" heuristic of `backup list`, so it degrades to a warning.
- `wtm remove` checks for uncommitted changes before taking the stack down.
  Refusing after the stack was already stopped left the worktree in place and
  the developer's dev server gone, for a removal that never happened. The
  message now says the stack is still running.
- `project create` and `project edit` warn when the compose file pins a
  `container_name`. Ports, volumes and the compose project name are rebased;
  a fixed container name is not, so the main stack and a worktree stack cannot
  both run, and docker only said so at the first start.
- `wtm doctor` reports what nothing reported before: the ports two projects
  would both publish (the per-project offset step is smaller than the spread
  of the default ports it shifts, so stacks of different projects can collide,
  with a docker bind error naming neither), and the volumes of removed
  worktrees, which squat the indices their ports came from and push every new
  worktree further out.
- Cancelling `project remove` says how to answer for a script, since a closed
  input reads as a no.

## [0.4.2] - 2026-08-23

### Fixed

- Every checkout-controlled write — worktree provisioning, `.env`
  generation, port rewrites, snapshot restores — now goes through the new
  `internal/safefile` package, which refuses to write through a symlink
  standing at the destination.
- An `.env` symlink is only followed when its target resolves inside the
  project, copying the values behind it into a regular file as before; one
  pointing outside is now skipped with a warning instead of being copied
  through.
- Rebasing a port for a worktree keeps the original host interface prefix
  (e.g. `127.0.0.1:`) instead of dropping it and binding the service to
  every interface. IPv6 `host_ip` bindings are still not rebased, unchanged
  from 0.4.x.
- Engine detection recognises more known server image variants and now
  warns on an image it cannot place, instead of silently defaulting to
  postgres without saying so.
- `forceSymlink` no longer refuses to replace a directory that holds only
  Finder's `.DS_Store` noise.
- `app_service` is validated on every path that can set it — creation,
  edit and the stepper alike — and re-validated at generation time; its
  temporary override file now lives under wtm's own directory instead of
  the shared system temp directory.
- `backup rm` deletes the backup directory again: the refresh lock file
  staying on disk no longer keeps an otherwise-empty directory behind.

## [0.4.1] - 2026-08-22

### Fixed

- Copies into a worktree no longer follow symlinks, in either direction. A
  branch tracking `.env` as a symlink, even one escaping the worktree, had
  the developer's env values written through the link at a path the branch
  chose, and the worktree never got its own file; the copy now replaces the
  link with a regular file. And a dangling source symlink, typically `.env`
  pointing at an `.env.local` not created yet, failed the whole create on a
  stat error instead of being skipped with a warning.
- The `.db-snapshot` and `.git-container` links no longer destroy real
  content standing at their path. Replacing the empty directory trees Docker
  materialises at missing bind-mount sources still works; a tracked file or
  a directory with files is now refused with a conflict message instead of
  being deleted.
- Refreshes of one project are serialised through a per-project lock: two at
  once fought over the same throwaway database and, for sqlite, the same
  temporary file. The second one fails fast rather than queue up to redo the
  first one's work.
- Engine detection matches the image's exact basename against an explicit
  list per engine, instead of a substring: `mysql-proxy` was taken for mysql
  and `mongo-backup-sidecar` for mongodb, and a `--no-input` registration
  recorded that wrong engine without any question asked.

## [0.4.0] - 2026-08-22

### Added

- MySQL, MariaDB and MongoDB join Postgres for the pre-migrated backup. Each
  engine lives behind one interface (readiness probe, throwaway database,
  dump command, generated restore script), and the central mechanism is
  untouched: the official images share Postgres' run-`initdb.d`-only-on-empty
  semantics. The engine is recorded as `db_engine` in the project's backup
  settings, empty meaning postgres so nothing changes for existing
  registrations; at registration it is detected from the database service's
  compose image and offered as the default, `--db-engine` overrides it, and
  `wtm doctor` shows it per project. Credentials are never stored nor passed
  in wtm's arguments: every engine command reads them from the container's
  own environment (`MYSQL_ROOT_PASSWORD`, `MONGO_INITDB_*`), expanded inside
  the container.
- SQLite, as the first file-based engine: no service, no probe, the snapshot
  is the database file itself. The migration still runs in the disposable app
  container, targeting a throwaway file collected through the app service's
  bind mount, and each worktree gets it copied to `db_path` (default
  `db.sqlite3`, `--db-path` to change it) only when nothing is there yet: a
  database being worked in is never overwritten. Chosen explicitly with
  `--db-engine sqlite`, there being no image to detect it from.
- This changelog.

### Fixed

- Every compose override name the detection knows is now copied into the
  worktree. Provisioning kept its own list of two names out of four, so a
  project using `compose.override.yml` or `docker-compose.override.yaml` had
  its override referenced by `-f` against the worktree without existing
  there, and `docker compose up` failed on a missing file.
- The registry lock is held through the kernel (flock, LockFileEx on Windows)
  instead of a lock file with a staleness heuristic. A killed wtm can no
  longer leave the registry locked, and the stat-then-remove takeover, which
  could delete the fresh lock a concurrent wtm had just taken, is gone with
  the whole stale concept.
- The migration environment values, typically a `DATABASE_URL` carrying a
  password, no longer appear in the docker arguments that error messages
  quote: docker reads a bare `-e KEY` from its own environment, so the values
  travel there instead.
- A `.env` created from scratch in a worktree is written `0600`. An existing
  file keeps its own permissions.
- The mysql readiness probe is an authenticated query, not `mysqladmin ping`:
  the image's init phase answers pings on the socket while root is not usable
  yet, and commands sent then were refused.

### Changed

- Compose files are parsed as YAML instead of line regexes. The old parser
  assumed two-space indentation and the short `ports:` syntax only, so a
  service using `target`/`published` or another indentation silently lost its
  port isolation; anchors and compose's `!override` tags now pass through
  too.
- `SECURITY.md` spells out the trust model: compose files run with Docker's
  power, so registering a repository means trusting it, and dumps carry the
  development database as it is, with no anonymization.
- Two dependencies join cobra: `gofrs/flock` and `gopkg.in/yaml.v3`. Nothing
  changes at runtime, `git` and `docker` remain the only tools required.

## [0.3.0] - 2026-08-17

### Added

- `wtm project edit <name>` changes a registered project, its backup settings
  included, touching only the flags it is given and printing what moved. Until
  now the only ways were to hand-edit `config.json` or to remove and re-register
  the project, which hands out a fresh port offset and forgets the recorded
  worktree indices: every stack already running would change ports and compose
  project name. `edit` never touches those two.
- `project create` without `--dir`, and `project edit` without any flag, ask for
  the settings one question at a time instead of expecting ten flags to be known
  in advance. The services declared in the project's compose file are offered
  when naming the database and application services, the migration questions
  only come up once the backup is enabled, and every question defaults to the
  current value. Flags and questions mix: what is passed on the command line
  becomes the answer offered by default. `--no-input` turns a missing value into
  an error, for scripts and CI.

### Fixed

- The files wtm drops beside a checkout (`.git-container`, `.db-snapshot`,
  `.wtm-snapshot.yaml`, `.wtm-ports.yaml`, and `.worktrees` in the main
  checkout) are recorded in the repository's `info/exclude`, so `git add -A` no
  longer stages them, `.worktrees` as an embedded git repository at that. That
  file is not versioned and is read from the common git-dir, so nothing reaches
  the project's history and one write covers every worktree.

### Changed

- Every source file now carries a single notion and has its `_test.go`
  counterpart: `worktree.go` had grown to 825 lines holding the lifecycle, the
  git plumbing, the provisioning, the ports and the docker stack side by side.
- Dead code removed: `composeFileEnv` and `joinComposeFiles` had lost their
  callers when the generated compose file started being passed as an explicit
  `-f`, and `stack.ReadPorts`/`ReadPortValues` when the endpoints started being
  recomputed from the allocations.
- CI fails on unused code (staticcheck), which `go vet` does not report.

## [0.2.1] - 2026-08-17

### Fixed

- The stack artifacts are laid down again on every `start`, not only at
  creation: the `*.env` copies, the compose overrides, the `.git-container` and
  `.db-snapshot` links. A worktree that had lost them, cut by an older wtm or
  cleaned up by hand, failed deep inside docker on a raw mount error, and docker
  materialised an empty directory at every missing bind-mount source. What the
  worktree already holds is left alone, an env file tweaked for the task at hand
  being its own state rather than a stale copy.

## [0.2.0] - 2026-08-17

### Added

- Each branch's worktree index is recorded in the registry (`worktree_indices`)
  and reused from there. A worktree created before this gets its index
  backfilled from the compose project label docker still carries, so existing
  stacks keep the ports their `.env` already has.

### Changed

- The index no longer derives from git's listing position. That order resorts
  alphabetically as worktrees come and go, which renumbered running stacks: the
  ports moved and the compose project name became unreachable.
- Registry writes go through a lock, so two concurrent registrations cannot pick
  the same port offset.

### Fixed

- The index resolver degrades instead of guessing when docker cannot be reached:
  a blind allocation is used for the current call only, never recorded, so a
  later resolution can still backfill for real. A partial docker survey (the
  container probe answers, the volume one does not) keeps what it found rather
  than discarding it, since missing volume labels can only understate leftovers.

## [0.1.1] - 2026-08-17

### Fixed

- `wtm create` checks out a branch that only exists on a remote, tracking it and
  fetching first in case it was pushed since the last fetch. It used to cut a
  new branch from base instead: same name, none of its commits, no upstream, and
  a divergence to sort out at the first push. Two remotes carrying the same
  branch name is an error rather than a guess, as git does.
- What reaches a generated script, a generated compose file or a path is
  validated, project name and service names included, since `config.json` can be
  hand-edited.

### Changed

- The go directive was lowered to the version actually needed, so the binary
  installs on older toolchains.

## [0.1.0] - 2026-08-14

First tagged release. The whole worktree lifecycle behind one binary:

- `create`, `start`, `stop`, `remove` and `list`, plus `exec` to run a command
  in the worktree's container, `run` to run one on the host from the worktree
  directory, and `path` for the shell to compose with. Creation sits behind an
  explicit `create` verb: the bare form turned any typo into a branch, a
  mistyped `wtm list` having created a branch named `list`.
- Ports are rebased for every worktree, including those a compose file writes as
  literals, through a generated override. The reference is the merged compose
  configuration, so a project that already remaps a port on purpose keeps it.
- wtm owns the database restore: it links the central dump, writes the restore
  script and generates the compose file mounting both, so nothing is asked of
  the project. `backup list` reports how far a dump has fallen behind by
  counting the commits touching migrations since the revision recorded next to
  it.
- No runtime dependency beyond `git` and `docker`. The dependency on
  worktree-compose was dropped, its port formula and `.env` markers kept
  identical so worktrees created with it keep working.
- A project without a compose file is not an error, there is simply no stack.

[Unreleased]: https://github.com/Hy0sh/worktree-manager/compare/v1.8.1...HEAD
[1.8.1]: https://github.com/Hy0sh/worktree-manager/compare/v1.8.0...v1.8.1
[1.8.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.7.1...v1.8.0
[1.7.1]: https://github.com/Hy0sh/worktree-manager/compare/v1.7.0...v1.7.1
[1.7.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.6.0...v1.7.0
[1.6.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.5.0...v1.6.0
[1.5.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.4.1...v1.5.0
[1.4.1]: https://github.com/Hy0sh/worktree-manager/compare/v1.4.0...v1.4.1
[1.4.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/Hy0sh/worktree-manager/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.28.0...v1.0.0
[0.28.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.27.1...v0.28.0
[0.27.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.27.0...v0.27.1
[0.27.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.17.1...v0.18.0
[0.17.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.17.0...v0.17.1
[0.17.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.14.1...v0.15.0
[0.14.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.14.0...v0.14.1
[0.14.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.13.1...v0.14.0
[0.13.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.13.0...v0.13.1
[0.13.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.8...v0.5.0
[0.4.8]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.7...v0.4.8
[0.4.7]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.6...v0.4.7
[0.4.6]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.5...v0.4.6
[0.4.5]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.4...v0.4.5
[0.4.4]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.3...v0.4.4
[0.4.3]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.2...v0.4.3
[0.4.2]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.1...v0.4.2
[0.4.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.2.1...v0.3.0
[0.2.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/Hy0sh/worktree-manager/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/Hy0sh/worktree-manager/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Hy0sh/worktree-manager/releases/tag/v0.1.0
