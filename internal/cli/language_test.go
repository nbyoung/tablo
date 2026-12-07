package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestProjectBeforeGateConditions is 3d4f T8: a project at 0.4.0 reads as
// before. A copy of gate-criteria-alone whose one commit is rewritten with
// version.yaml at 0.4.0, under the same author, date and message, gives the
// entry's data and diagnostics in each of nine commands at provenance, once
// the copy's commit reads as the entry's.
func TestProjectBeforeGateConditions(t *testing.T) {
	quiet(t)
	original := entry(t, "gate-criteria-alone")
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on the path")
	}
	git := func(dir string, env []string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "LC_ALL=C", "TZ=UTC"), env...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return strings.TrimSpace(string(out))
	}
	was := git(original, nil, "rev-parse", "HEAD")
	copied := filepath.Join(t.TempDir(), "gate-criteria-alone")
	git(original, nil, "clone", "-q", "--no-local", original, copied)
	git(copied, nil, "remote", "remove", "origin")
	if err := os.WriteFile(filepath.Join(copied, ".tableaux", "version.yaml"), []byte("tableaux: 0.4.0\ntrunk: main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	committer := strings.Split(git(copied, nil, "log", "-1", "--format=%cn%n%ce%n%cI"), "\n")
	git(copied, []string{"GIT_COMMITTER_NAME=" + committer[0], "GIT_COMMITTER_EMAIL=" + committer[1], "GIT_COMMITTER_DATE=" + committer[2]},
		"commit", "-q", "-a", "--amend", "--no-gpg-sign", "-C", "HEAD")
	now := git(copied, nil, "rev-parse", "HEAD")
	if now == was || git(copied, nil, "log", "-1", "--format=%an %ae %aI %cn %ce %cI %B") != git(original, nil, "log", "-1", "--format=%an %ae %aI %cn %ce %cI %B") {
		t.Fatalf("the rewritten commit %s differs from %s in more than its tree", now, was)
	}

	// read returns the data and the diagnostics a command writes.
	read := func(dir string, args []string) (int, string) {
		t.Helper()
		r := run(t, append([]string{"-C", dir, "--viewer", "olive@example.org", "--json"}, args...)...)
		var doc map[string]json.RawMessage
		if err := json.Unmarshal([]byte(r.stdout), &doc); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, r.stderr)
		}
		return r.code, string(doc["data"]) + "\n" + string(doc["diagnostics"])
	}
	for _, args := range [][]string{
		{"validate"},
		{"gates", "--level", "provenance"},
		{"tableau", "--historical", "--level", "provenance"},
		{"history", "--level", "provenance"},
		{"audit", "--now", "2026-09-28", "--level", "provenance"},
		{"assignment", "--level", "provenance"},
		{"authority", "--level", "provenance"},
		{"blockage", "--level", "provenance"},
		{"queue", "--level", "provenance"},
	} {
		wantCode, want := read(original, args)
		gotCode, got := read(copied, args)
		got = strings.ReplaceAll(got, now, was)
		if gotCode != wantCode || got != want {
			t.Errorf("%v at 0.4.0: exit %d, the entry's %d; the data and diagnostics differ:\n%s\nthe entry's:\n%s", args, gotCode, wantCode, got, want)
		}
	}
}
