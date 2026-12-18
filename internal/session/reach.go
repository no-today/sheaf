package session

import (
	"strings"

	"sheaf/internal/index"
)

// originHeads are the tips of every branch on origin.
func originHeads(r *index.Repo) []int32 {
	var heads []int32
	for _, ref := range r.Refs {
		if strings.HasPrefix(ref.Name, "refs/remotes/origin/") && !strings.HasSuffix(ref.Name, "/HEAD") {
			heads = append(heads, ref.Commit)
		}
	}
	return heads
}

// baseHeads are the base and the remote branches of the same name: the main line as far as it is known.
func baseHeads(r *index.Repo, base int32, baseName string) []int32 {
	heads := []int32{base}
	baseBranch := branchName(r, baseName)
	for _, ref := range r.Refs {
		if b, ok := remoteBranch(ref.Name); ok && b == baseBranch {
			heads = append(heads, ref.Commit)
		}
	}
	return heads
}
