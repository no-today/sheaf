package track

import (
	"os"
	"path/filepath"
	"testing"

	"sheaf/internal/session"
	"sheaf/internal/testutil"
)

// TestOutlineDiscardsUncommittedFile: a file the outline lists for its uncommitted changes shows, under the pointer, a
// button that discards them once confirmed in place; a committed file shows none.
func TestOutlineDiscardsUncommittedFile(t *testing.T) {
	root := fixture(t)
	repo := filepath.Join(root, "repo-a")
	before, err := os.ReadFile(filepath.Join(repo, "y.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "y.txt"), []byte("1\ndirty\nmore\n"), 0644); err != nil {
		t.Fatal(err)
	}
	h := openAt(t, root, "zh-Hans")
	h.TT.SetSize(1440, 900)
	p, w := h.p, tr.For("zh-Hans")
	h.Until("worktree files", func() bool { return !p.filesBusy && len(p.stream.Files()) == 2 && p.stream.Loaded() == 2 })
	fs := p.stream.Files()
	committed, dirty := fs[0], fs[1]
	if committed.Source.(session.AggFile).Worktree || !dirty.Source.(session.AggFile).Worktree {
		t.Fatalf("files: %+v", fs)
	}
	hover := func(f string) {
		t.Helper()
		h.TT.Frame()
		a, ok := h.TT.Access(f)
		if !ok {
			t.Fatalf("no %q", f)
		}
		h.TT.Move(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
		h.TT.Frame()
		h.TT.Frame()
	}

	hover("outline " + committed.Group + "/" + committed.Path)
	if _, ok := h.TT.Access(w.DiscardFile); ok {
		t.Fatal("a committed file offers to discard")
	}
	hover("outline " + dirty.Group + "/y.txt")
	if _, ok := h.TT.Access(w.DiscardFile); !ok {
		t.Fatalf("no discard button under the pointer: %q", h.TT.Texts())
	}
	h.Shot("outline-discard-hover-zh-Hans")
	if err := h.TT.Click(w.DiscardFile); err != nil {
		t.Fatal(err)
	}
	h.TT.Frame()
	if _, ok := h.TT.Access(w.DiscardOK); !ok {
		t.Fatalf("no in-place confirmation: %q", h.TT.Texts())
	}
	h.Shot("outline-discard-confirm-zh-Hans")
	// Leaving the row takes the question back.
	hover("outline " + committed.Group + "/" + committed.Path)
	hover("outline " + dirty.Group + "/y.txt")
	if _, ok := h.TT.Access(w.DiscardOK); ok {
		t.Fatal("the question outlived the pointer")
	}
	if err := h.TT.Click(w.DiscardFile); err != nil {
		t.Fatal(err)
	}
	h.TT.Frame()
	if err := h.TT.Click(w.DiscardOK); err != nil {
		t.Fatal(err)
	}
	h.Until("y.txt discarded", func() bool { return !p.filesBusy && len(p.stream.Files()) == 1 })
	if b, _ := os.ReadFile(filepath.Join(repo, "y.txt")); string(b) != string(before) {
		t.Fatalf("y.txt not back to HEAD: %q", b)
	}
	if out := testutil.NewRepoAt(t, repo).Git("status", "--porcelain"); out != "" {
		t.Errorf("still uncommitted: %q", out)
	}
	if p.pending {
		t.Error("the page holds a change it made itself")
	}
}
