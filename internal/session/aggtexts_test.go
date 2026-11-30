package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sheaf/internal/query"
	"sheaf/internal/testutil"
)

func TestTagAggTexts(t *testing.T) {
	testutil.Isolate(t)
	root := t.TempDir()
	r := testutil.NewRepo(t, filepath.Join(root, "repo"))
	r.Commit("init", map[string]string{"a": "base\n", "merge": "original\n", "gone": "old\n"})
	r.Git("checkout", "-q", "-b", "feat")
	r.Commit("topic edits", map[string]string{"a": "feature\n", "merge": "feature edit\n", "added": "new\n", "gone": ""})
	r.Git("checkout", "-q", "master")
	r.Commit("advance master", map[string]string{"upstream": "upstream\n"})
	r.Git("checkout", "-q", "feat")
	r.Git("merge", "-q", "--no-ff", "--no-commit", "master")
	r.Commit("topic manual merge", map[string]string{"merge": "resolution\n"})
	r.Commit("outside filter", map[string]string{"a": "tip\n"})
	r.Git("checkout", "-q", "master")
	r.Commit("master diverges", map[string]string{"a": "upstream version\n"})
	r.Git("checkout", "-q", "feat")
	for path, text := range map[string]string{"a": "disk\n", "untracked": "local\n"} {
		if err := os.WriteFile(filepath.Join(r.Dir, path), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, err := Open(t.Context(), root, Options{DataDir: t.TempDir(), CacheDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	if err := s.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	in := TagAggInput{Base: "master", Cond: &query.Conditions{Q: "topic", Authors: []string{}, Branches: []string{"feat"}}}
	if _, err := s.TagAggRemerge(t.Context(), in); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, mode, base, path string
		worktree, untracked    bool
		whole                  bool
		old, new, latest       string
		deleted                bool
	}{
		{"worktree entry", DiffBase, "master", "a", true, false, true, "tip", "disk", "", false},
		{"worktree mode", DiffWorktree, "master", "a", false, false, true, "tip", "disk", "", false},
		{"untracked", DiffWorktree, "master", "untracked", false, true, true, "", "local", "", false},
		{"branch tip", DiffBase, "master", "a", false, false, true, "base", "tip", "", false},
		{"merged worktree", "", "master", "a", false, false, true, "base", "disk", "", false},
		{"range addition", DiffBase, "master", "added", false, false, true, "", "new", "", false},
		{"range deletion", DiffBase, "master", "gone", false, false, true, "old", "", "", false},
		{"edited merge", DiffBase, "master", "merge", false, false, false, "", "", "resolution", false},
		{"latest matching commit", DiffBase, "missing", "a", false, false, false, "", "", "feature", false},
		{"deleted in matching commit", DiffBase, "missing", "gone", false, false, false, "", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := in
			input.DiffMode, input.Base = tc.mode, tc.base
			tx, err := s.TagAggTexts(t.Context(), input, "repo", tc.path, "", tc.untracked, tc.worktree)
			if err != nil || tx.Whole != tc.whole || tx.Deleted != tc.deleted || strings.Join(tx.Texts.Old.Lines, "\n") != tc.old || strings.Join(tx.Texts.New.Lines, "\n") != tc.new || strings.Join(tx.Latest.Lines, "\n") != tc.latest {
				t.Fatalf("texts %+v, %v", tx, err)
			}
		})
	}
}
