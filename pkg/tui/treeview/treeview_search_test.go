package treeview

import (
	"slices"
	"strings"
	"testing"

	"github.com/darksworm/argonaut/pkg/api"
)

func s5FilteredApps(query string) *TreeView {
	v := p5TwoApps(100, 30)
	v.SetFilter(query)
	return v
}

func s5ShownUIDs(v *TreeView) []string {
	uids := make([]string, 0, len(v.order))
	for _, n := range v.order {
		uids = append(uids, n.uid)
	}
	return uids
}

func s5CheckShown(t *testing.T, v *TreeView, want ...string) {
	t.Helper()
	if got := s5ShownUIDs(v); !slices.Equal(got, want) {
		t.Errorf("rows %v, want %v", got, want)
	}
}

func s5CheckCursor(t *testing.T, v *TreeView, want string) {
	t.Helper()
	if v.SelectedUID != want || v.order[v.SelectedIndex()].uid != want {
		t.Errorf("cursor on row %d %q, want %s", v.SelectedIndex(), v.SelectedUID, want)
	}
}

func TestS5_FilterShowsOnlyTheRowsThatMatch(t *testing.T) {
	v := s5FilteredApps("migrate")

	s5CheckShown(t, v, "alpha::job", "alpha::jpod")
	if v.MatchCount() != 2 || v.VisibleCount() != 2 {
		t.Errorf("%d matches in %d rows, want 2 in 2", v.MatchCount(), v.VisibleCount())
	}
}

func TestS5_FilterFindsARowInsideAFoldedBranch(t *testing.T) {
	v := p5TwoApps(100, 30)
	p5Collapse(t, v, "demo::rs")

	v.SetFilter("web-6d4-a")

	s5CheckShown(t, v, "demo::pod1")
}

func TestS5_FilteredRowsAreAFlatListWithoutTreeLinesOrGaps(t *testing.T) {
	v := p5TwoApps(100, 30)
	p5Collapse(t, v, "demo::rs")

	v.SetFilter("healthy")

	lines := strings.Split(stripANSI(v.Render()), "\n")
	if len(lines) != v.VisibleCount() || v.VisibleLineCount() != v.VisibleCount() {
		t.Errorf("%d lines, %d counted, for %d rows", len(lines), v.VisibleLineCount(), v.VisibleCount())
	}
	for _, line := range lines {
		if strings.ContainsAny(line, "│├└▸") || strings.Contains(line, "(+") || strings.HasPrefix(line, " ") {
			t.Errorf("row %q carries tree drawing", line)
		}
	}
}

func TestS5_FilterShowsAResourceWithTwoParentsOnce(t *testing.T) {
	v := p5NewView(100, 30)
	v.UpsertAppTree("demo", p5Tree(
		p5Res{uid: "a", kind: "Deployment", name: "a"},
		p5Res{uid: "b", kind: "Deployment", name: "b"},
		p5Res{uid: "shared", kind: "Pod", name: "shared", parents: []string{"a", "b"}},
	))

	v.SetFilter("shared")

	s5CheckShown(t, v, "demo::shared")
}

func TestS5_FilterKeepsTheCursorOnItsResourceWhileItMatches(t *testing.T) {
	v := p5TwoApps(100, 30)
	v.SetSelectedIndex(p5Index(t, v, "demo::pod2"))

	v.SetFilter("web")

	s5CheckCursor(t, v, "demo::pod2")
}

func TestS5_FilterPutsTheCursorOnTheFirstMatchWhenItsResourceIsFilteredOut(t *testing.T) {
	v := p5TwoApps(100, 30)
	v.SetSelectedIndex(p5Index(t, v, "demo::cm"))

	v.SetFilter("migrate")

	s5CheckCursor(t, v, "alpha::job")
}

func TestS5_ClearingTheFilterBringsTheTreeBackWithTheCursorOnItsResource(t *testing.T) {
	v := p5TwoApps(100, 30)
	rowsOfTheWholeTree := s5ShownUIDs(v)
	v.SetFilter("migrate")
	v.SetSelectedIndex(1)

	v.ClearFilter()

	s5CheckShown(t, v, rowsOfTheWholeTree...)
	s5CheckCursor(t, v, "alpha::jpod")
}

func TestS5_ClearingTheFilterUnfoldsTheBranchOfTheCursor(t *testing.T) {
	v := p5TwoApps(100, 30)
	p5Collapse(t, v, "demo::rs")
	v.SetFilter("web-6d4-a")

	v.ClearFilter()

	s5CheckCursor(t, v, "demo::pod1")
}

func TestS5_AFilterWithoutMatchesGivesTheCursorBackWhenItChangesOrClears(t *testing.T) {
	leave := map[string]func(v *TreeView){
		"cleared":                  func(v *TreeView) { v.ClearFilter() },
		"emptied":                  func(v *TreeView) { v.SetFilter("") },
		"changed to one it is in":  func(v *TreeView) { v.SetFilter("web") },
		"changed after more typed": func(v *TreeView) { v.SetFilter("no such resource at all"); v.SetFilter("service") },
	}
	for name, leaveFilter := range leave {
		t.Run(name, func(t *testing.T) {
			v := p5TwoApps(100, 30)
			v.SetSelectedIndex(p5Index(t, v, "demo::svc"))
			v.SetFilter("no such resource")

			leaveFilter(v)

			s5CheckCursor(t, v, "demo::svc")
		})
	}
}

func TestS5_AFilterWithoutMatchesSaysSo(t *testing.T) {
	v := s5FilteredApps("no such resource")

	if got := stripANSI(v.Render()); got != "(no matches)" || v.MatchCount() != 0 {
		t.Errorf("rendered %q with %d matches, want (no matches) with 0", got, v.MatchCount())
	}
}

func TestS5_FoldingKeysDoNothingWhileFiltered(t *testing.T) {
	v := s5FilteredApps("web")
	v.SetSelectedIndex(p5Index(t, v, "demo::rs"))

	v.handleTreeKey("left")
	v.handleTreeKey("h")
	v.ClearFilter()

	p5Index(t, v, "demo::pod1")
	s5CheckCursor(t, v, "demo::rs")
}

func TestS5_ALiveUpdateKeepsTheFilter(t *testing.T) {
	v := s5FilteredApps("web")
	v.SetSelectedIndex(p5Index(t, v, "demo::pod2"))

	v.UpsertAppTree("demo", p6DemoTreeWithout("pod1"))

	s5CheckShown(t, v, "demo::dep", "demo::rs", "demo::pod2", "demo::svc")
	s5CheckCursor(t, v, "demo::pod2")
}

func TestS5_AStatusChangeBringsARowIntoTheFilter(t *testing.T) {
	v := s5FilteredApps("degraded")
	degraded := "Degraded"

	v.SetResourceStatuses("demo", []api.ResourceStatus{
		{Kind: "ConfigMap", Namespace: "prod", Name: "settings", Health: &api.ResourceHealth{Status: &degraded}},
	})

	if !slices.Contains(s5ShownUIDs(v), "demo::cm") {
		t.Errorf("rows %v, want demo::cm among them", s5ShownUIDs(v))
	}
}

func TestS5_FilterMatchesEveryFieldOfARowInAnyCase(t *testing.T) {
	v := p5NewView(100, 30)
	v.UpsertAppTree("shop", p5Tree(
		p5Res{uid: "db", kind: "StatefulSet", name: "Billing", ns: "Payments", health: "Degraded", status: "OutOfSync"},
		p5Res{uid: "cm", kind: "ConfigMap", name: "settings", ns: "prod", health: "Healthy", status: "Synced"},
	))
	for _, query := range []string{"statefulset", "billing", "payments", "degraded", "outofsync", "BILLING", "  billing "} {
		v.ClearFilter()
		v.SetSelectedIndex(0)
		v.SetFilter(query)
		if v.MatchCount() != 1 || v.SelectedUID != "shop::db" {
			t.Errorf("filter %q: %d matches, first on %q, want 1 on shop::db", query, v.MatchCount(), v.SelectedUID)
		}
	}
}

func TestS5_AFilterOfSeveralWordsShowsOnlyRowsThatMatchEveryWord(t *testing.T) {
	cases := map[string][]string{
		"pod web":         {"demo::pod1", "demo::pod2"},
		"web   POD":       {"demo::pod1", "demo::pod2"},
		"pod progressing": {"demo::pod2"},
		"pod migrate db":  {"alpha::jpod"},
		"pod settings":    {},
	}
	for query, want := range cases {
		t.Run(query, func(t *testing.T) {
			s5CheckShown(t, s5FilteredApps(query), want...)
		})
	}
}
