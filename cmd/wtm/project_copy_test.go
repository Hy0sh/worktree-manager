package main

import (
	"slices"
	"testing"

	"github.com/Hy0sh/worktree-manager/internal/config"
)

func TestCopyReplacesTheListAndAnEmptyOneClearsIt(t *testing.T) {
	f, cmd := parsedFlags(t, "--copy", ".env.local", "--copy", "config/*.local.json")
	u, err := f.update(cmd)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	p, _ := u.Apply(config.Project{Copy: []string{"old"}})
	if want := []string{".env.local", "config/*.local.json"}; !slices.Equal(p.Copy, want) {
		t.Fatalf("copy = %v, want %v", p.Copy, want)
	}

	f, cmd = parsedFlags(t, "--copy", "")
	u, err = f.update(cmd)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if p, _ = u.Apply(p); len(p.Copy) != 0 {
		t.Fatalf("copy = %v, --copy '' should clear it", p.Copy)
	}
}

func TestWorktreeincludeFlagSwitchesTheSettingBothWays(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want *bool
	}{
		{[]string{"--worktreeinclude"}, flagValue(true)},
		{[]string{"--worktreeinclude=false"}, flagValue(false)},
		{nil, nil},
	} {
		f, cmd := parsedFlags(t, tc.args...)
		u, err := f.update(cmd)
		if err != nil {
			t.Fatalf("update %v: %v", tc.args, err)
		}
		gotNil, wantNil := u.Worktreeinclude == nil, tc.want == nil
		if gotNil != wantNil || (!gotNil && *u.Worktreeinclude != *tc.want) {
			t.Fatalf("%v: worktreeinclude = %v, want %v", tc.args, u.Worktreeinclude, tc.want)
		}
	}
}

func flagValue(b bool) *bool { return &b }

func TestEmptyExtraDatabaseClearsTheList(t *testing.T) {
	f, cmd := parsedFlags(t, "--extra-database", "")
	u, err := f.update(cmd)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if u.ExtraDatabases == nil {
		t.Fatal("--extra-database '' gave nil, which means leave as is")
	}
	if p, _ := u.Apply(config.Project{Backup: &config.Backup{ExtraDatabases: []string{"old"}}}); len(p.Backup.ExtraDatabases) != 0 {
		t.Fatalf("extra databases = %v, want none", p.Backup.ExtraDatabases)
	}
}

// The pattern is joined under the project root and under every worktree.
func TestCopyRefusesAPatternLeavingTheProject(t *testing.T) {
	for _, pattern := range []string{"../secrets.json", "/etc/passwd", "config/[.json"} {
		f, cmd := parsedFlags(t, "--copy", pattern)
		if _, err := f.update(cmd); err == nil {
			t.Fatalf("--copy %q should be refused", pattern)
		}
	}
}
