package engine

import (
	"slices"
	"testing"
	"unsafe"

	"sheaf/internal/index"
)

// Update must give the search text New gives, whatever happened to the repo, and share it when nothing did.
func TestUpdateMatchesNew(t *testing.T) {
	repo := func(name, gitDir string, subjects ...string) *index.Repo {
		r := &index.Repo{Name: name, GitDir: gitDir}
		for _, s := range subjects {
			oid := make([]byte, 20)
			copy(oid, s)
			r.Hash, r.Time, r.Subject = append(r.Hash, oid...), append(r.Time, 0), append(r.Subject, s)
		}
		return r
	}
	old := repo("Web", "/web", "One", "Two")
	prev := New(&index.Index{Repos: []*index.Repo{old}, Paths: []string{"A.go", "B.go"}})
	for _, tc := range []struct {
		name   string
		repos  []*index.Repo
		paths  []string
		shared bool
	}{
		{"unchanged", []*index.Repo{old}, []string{"A.go", "B.go"}, true},
		{"refs moved only", []*index.Repo{repo("Web", "/web", "One", "Two")}, []string{"A.go", "B.go"}, true},
		{"appended", []*index.Repo{repo("Web", "/web", "One", "Two", "Three")}, []string{"A.go", "B.go", "C.go"}, false},
		{"renamed", []*index.Repo{repo("App", "/web", "One", "Two")}, []string{"A.go", "B.go"}, false},
		{"read from scratch", []*index.Repo{repo("Web", "/web", "Two", "One")}, []string{"B.go", "A.go"}, false},
		{"shorter", []*index.Repo{repo("Web", "/web", "One")}, []string{"A.go"}, false},
		{"another repo first", []*index.Repo{repo("Api", "/api", "Zero"), old}, []string{"A.go", "B.go"}, false},
		{"gone", nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ix := &index.Index{Repos: tc.repos, Paths: tc.paths}
			got, want := Update(prev, ix), New(ix)
			if !slices.EqualFunc(got.lower, want.lower, slices.Equal) || !slices.Equal(got.pathLower, want.pathLower) {
				t.Fatalf("Update = %q %q, New = %q %q", got.lower, got.pathLower, want.lower, want.pathLower)
			}
			if tc.shared && unsafe.SliceData(got.lower[0]) != unsafe.SliceData(prev.lower[0]) {
				t.Error("the text of an unchanged repo was built again")
			}
		})
	}
}
