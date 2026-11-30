package gitview

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"sheaf/internal/gitcli"
)

// ComparisonBase returns the excluded merge base in Git's expansion of base...head.
func ComparisonBase(ctx context.Context, dir, base, head string) (string, error) {
	out, err := gitcli.Output(ctx, dir, "rev-parse", "--revs-only", base+"..."+head)
	if err != nil {
		return "", err
	}
	for field := range strings.FieldsSeq(string(out)) {
		if oid, ok := strings.CutPrefix(field, "^"); ok {
			return oid, nil
		}
	}
	return "", fmt.Errorf("no merge base for %s and %s", base, head)
}

// RevisionFileText also accepts HEAD and distinguishes an absent path from a failed read.
func RevisionFileText(ctx context.Context, dir, rev, path string) (lines []string, binary, cut bool, err error) {
	if rev == "HEAD" {
		lines, binary, cut, err = UncommittedText(ctx, dir, "head", path)
	} else {
		oid, parseErr := gitcli.ParseOid(rev)
		if parseErr != nil {
			return nil, false, false, parseErr
		}
		lines, binary, cut, err = FileText(ctx, dir, oid, path)
	}
	if err == nil {
		return lines, binary, cut, nil
	}
	// A failed show can mean either a missing path or a broken read. Only the former is an empty side.
	_, checkErr := gitcli.Output(ctx, dir, "rev-parse", "--verify", "--quiet", "--end-of-options", rev+":"+path)
	var exit interface{ ExitCode() int }
	if errors.As(checkErr, &exit) && exit.ExitCode() == 1 {
		return nil, false, false, fs.ErrNotExist
	}
	return nil, false, false, err
}
