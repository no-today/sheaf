package session

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"weak"

	"sheaf/internal/engine"
	"sheaf/internal/index"
	"sheaf/internal/query"
	"sheaf/internal/testutil"
)

// A window stays open for days while every commit and fetch makes a new index version: whatever keeps an old one
// alive grows without end.
func TestOldIndexVersionsAreReleased(t *testing.T) {
	testutil.Isolate(t)
	root := t.TempDir()
	r := testutil.NewRepo(t, filepath.Join(root, "r"))
	r.Commit("init", map[string]string{"a.txt": "0\n"})
	r.Git("branch", "-M", "master")
	r.Git("update-ref", "refs/remotes/origin/master", "master")
	r.Git("checkout", "-q", "-b", "feat-PAY-142")
	r.Commit("PAY-142 start", map[string]string{"a.txt": "start\n"})
	s, err := Open(t.Context(), root, Options{DataDir: t.TempDir(), CacheDir: t.TempDir(), NoAutoRefresh: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Refresh(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.RefreshDirty(t.Context(), nil, false) // the stage, which asks what master reaches, waits for the uncommitted counts
	if err := s.Track("PAY-142"); err != nil {
		t.Fatal(err)
	}
	in := TagAggInput{Cond: &query.Conditions{Q: "PAY-142", Authors: []string{}}, Requirement: "PAY-142"}
	read := func() {
		t.Helper()
		s.Info()
		if _, err := s.Requirements(t.Context()); err != nil {
			t.Fatal(err)
		}
		if _, err := s.TagAggCommits(in, "", false); err != nil {
			t.Fatal(err)
		}
	}
	var engines []weak.Pointer[engine.Engine]
	var repos []weak.Pointer[index.Repo]
	const updates = keepResults + 4
	for i := range updates {
		read()
		engines = append(engines, weak.Make(s.eng))
		repos = append(repos, weak.Make(s.eng.Index().Repos[0]))
		r.Commit(fmt.Sprintf("PAY-142 step %d", i), map[string]string{"a.txt": fmt.Sprintln(i)})
		if err := s.UpdateRepos(t.Context(), []string{"r"}); err != nil {
			t.Fatal(err)
		}
	}
	read()
	var liveEngines, liveRepos int
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		runtime.GC()
		liveEngines, liveRepos = 0, 0
		for i := range engines {
			if engines[i].Value() != nil {
				liveEngines++
			}
			if repos[i].Value() != nil {
				liveRepos++
			}
		}
		if liveEngines == 0 && liveRepos < keepResults {
			break
		}
	}
	if liveEngines > 0 {
		t.Errorf("%d of %d old engines still held", liveEngines, updates)
	}
	if liveRepos >= keepResults { // the results still paged hold theirs
		t.Errorf("%d of %d old repo versions still held, want fewer than the %d results kept", liveRepos, updates, keepResults)
	}
}

func TestStatsCacheDropsOldWorktreeCounts(t *testing.T) {
	var c statsCache
	load := func(k statsKey) {
		t.Helper()
		if _, err := c.load(t.Context(), k, func() ([]FileStat, error) { return nil, nil }); err != nil {
			t.Fatal(err)
		}
	}
	commits := statsKey{dir: "r", from: "a", to: "b"}
	other := statsKey{dir: "other", from: "a", to: toHeadWorktree, epoch: 1}
	load(commits)
	load(other)
	for epoch := range uint64(5) {
		load(statsKey{dir: "r", from: "a", to: toHeadWorktree, epoch: epoch})
		load(statsKey{dir: "r", from: "a", to: toWorktree, epoch: epoch})
	}
	want := []statsKey{commits, other, {dir: "r", from: "a", to: toHeadWorktree, epoch: 4}, {dir: "r", from: "a", to: toWorktree, epoch: 4}}
	for _, k := range want {
		if c.m[k] == nil {
			t.Errorf("%+v was dropped", k)
		}
	}
	if len(c.m) != len(want) {
		t.Errorf("%d counts kept, want %d", len(c.m), len(want))
	}
	for i := range 2 * statsLimit {
		load(statsKey{dir: "r", from: fmt.Sprint(i), to: "b"})
	}
	if len(c.m) > statsLimit {
		t.Errorf("%d counts kept, over the limit of %d", len(c.m), statsLimit)
	}
}
