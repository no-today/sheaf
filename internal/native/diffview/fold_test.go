package diffview

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestFindRevealsFoldedMatch(t *testing.T) {
	for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
		t.Run(fmt.Sprint(layout), func(t *testing.T) {
			prefix := strings.Repeat("context\n", 175)
			suffix := strings.Repeat("more\n", 50) + "needle\n"
			s := New([]File{{Path: "a.txt", Texts: &Texts{Old: prefix + "old\n" + suffix, New: prefix + "new\n" + suffix}}}, nil)
			t.Cleanup(s.Close)
			s.Layout, s.ToolsOutside = layout, true
			tt := tester(s)
			d := s.Diff()
			const line = 226
			if d.LineTop(editor.DiffNew, line) != d.LineTop(editor.DiffNew, line+1) {
				t.Fatal("match should start inside a fold")
			}
			if err := tt.Click(tr.For("en-US").ExpandUp); err != nil {
				t.Fatal(err)
			}
			s.Find()
			tt.Frame()
			if top := d.LineTop(editor.DiffNew, 175); top < d.ScrollY() || top >= d.ScrollY()+d.ViewportHeight() {
				t.Fatalf("opening find left the initial match offscreen: top %.0f, scroll %.0f", top, d.ScrollY())
			}
			tt.Type("needle")
			tt.Frame()
			top, bottom := d.LineTop(editor.DiffNew, line), d.LineTop(editor.DiffNew, line+1)
			if d.CursorPos().Line != line || bottom <= top || top < d.ScrollY() || bottom > d.ScrollY()+d.ViewportHeight() {
				t.Fatalf("match at %v, rows %.0f..%.0f, viewport %.0f..%.0f", d.CursorPos(), top, bottom, d.ScrollY(), d.ScrollY()+d.ViewportHeight())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if s.WholeFile() || d.LineTop(editor.DiffNew, line) != d.LineTop(editor.DiffNew, line+1) {
				t.Fatal("closing find should restore the folded tail")
			}
			if d.LineTop(editor.DiffNew, 100) == d.LineTop(editor.DiffNew, 101) {
				t.Fatal("closing find lost the manual expansion before the change")
			}
		})
	}
}

func TestFoldControlsExpandLinesAndKeepNavigation(t *testing.T) {
	for _, locale := range []string{"zh-Hans", "en-US"} {
		w := tr.For(locale)
		for _, layout := range []editor.DiffLayout{editor.DiffSplit, editor.DiffUnified} {
			for _, tc := range []struct {
				name  string
				label string
				mods  ui.Modifiers
				left  int
			}{
				{"up by a step", w.ExpandUp, 0, 27},
				{"all by label", w.ExpandAll, 0, 0},
				{"all with shift", w.ExpandUp, ui.Shift, 0},
			} {
				t.Run(fmt.Sprintf("%s/%d/%s", locale, layout, tc.name), func(t *testing.T) {
					s := New([]File{{Path: "a.txt", Texts: changedAt(50, 150, 250)}}, nil)
					t.Cleanup(s.Close)
					s.Layout = layout
					tt := tester(s)
					tt.SetLocale(locale)
					s.Diff().ExpansionLines = 20
					tt.Frame()
					if err := tt.Click("a.txt"); err != nil {
						t.Fatal(err)
					}
					if _, shown := tt.Find(w.Folded(47)); !shown {
						t.Fatalf("missing initial fold: %q", tt.Texts())
					}
					if err := tt.ClickWith(tc.mods, tc.label); err != nil {
						t.Fatal(err)
					}
					if _, shown := tt.Find(w.Folded(47)); shown {
						t.Fatal("the first gap did not expand")
					}
					if tc.left > 0 {
						if _, shown := tt.Find(w.Folded(tc.left)); !shown {
							t.Fatalf("missing remaining %d-line gap: %q", tc.left, tt.Texts())
						}
					}
					tt.Key(0, ui.KeyDown)
					if got := where(s); got != "a.txt 1" {
						t.Fatalf("navigation after expansion: %s", got)
					}
				})
			}
		}
	}
}
