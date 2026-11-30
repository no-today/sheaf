package session

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"

	"sheaf/internal/gitview"
)

// AggTexts carries both sides of a range, or the latest matching commit's file for a per-commit diff.
type AggTexts struct {
	Texts   DiffTexts
	Whole   bool
	Latest  FileText
	Deleted bool
}

func (s *Session) TagAggTexts(ctx context.Context, in TagAggInput, row, path, oldPath string, untracked, worktree bool) (AggTexts, error) {
	ctx = s.git(ctx, "commitTexts")
	a, err := s.diffRow(ctx, in, row)
	if err != nil {
		return AggTexts{}, err
	}
	worktree = worktree || a.mode == DiffWorktree
	if !worktree && (a.base < 0 || a.branch < 0 || len(a.handsOf(path, a.scope)) > 0) {
		for _, commit := range a.commits {
			if a.changedPath(commit, path) {
				latest, deleted, err := revisionText(ctx, a.r.Dir, a.r.Oid(commit).String(), path)
				return AggTexts{Latest: latest, Deleted: deleted}, err
			}
		}
		return AggTexts{Deleted: true}, nil
	}
	dir := a.r.Dir
	onDisk := worktree || a.view.Worktree != "" && a.mode != DiffBase && a.mode != DiffStage
	if onDisk {
		dir = a.view.Worktree
		if dir == "" {
			return AggTexts{}, fmt.Errorf("no worktree for %s", row)
		}
	}
	head := "HEAD"
	if !onDisk {
		head = a.r.Oid(a.branch).String()
	}
	var texts DiffTexts
	if !onDisk || !untracked {
		base := "HEAD"
		if !worktree {
			base, err = gitview.ComparisonBase(ctx, dir, a.r.Oid(a.base).String(), head)
			if err != nil {
				return AggTexts{}, err
			}
		}
		texts.Old, _, err = revisionText(ctx, dir, base, cmp.Or(oldPath, path))
		if err != nil {
			return AggTexts{}, err
		}
	}
	if onDisk {
		lines, binary, cut, err := gitview.UncommittedText(ctx, dir, "worktree", path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return AggTexts{}, fmt.Errorf("worktree text of %s: %w", path, err)
		}
		texts.New = FileText{Lines: lines, Binary: binary, Cut: cut}
	} else {
		texts.New, _, err = revisionText(ctx, dir, head, path)
		if err != nil {
			return AggTexts{}, err
		}
	}
	return AggTexts{Texts: texts, Whole: true}, nil
}

func revisionText(ctx context.Context, dir, rev, path string) (FileText, bool, error) {
	lines, binary, cut, err := gitview.RevisionFileText(ctx, dir, rev, path)
	if errors.Is(err, fs.ErrNotExist) {
		return FileText{}, true, nil
	}
	if err != nil {
		return FileText{}, false, fmt.Errorf("read %s at %s: %w", path, rev, err)
	}
	return FileText{Lines: lines, Binary: binary, Cut: cut}, false, nil
}
