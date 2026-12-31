package main

import (
	"strings"
	"testing"

	"github.com/darksworm/argonaut/pkg/model"
)

func treeFilterPress(m *Model, keys ...string) {
	for _, key := range keys {
		m.handleKeyMsg(charKey(key))
	}
}

func treeFilterTyped(query string) *Model {
	m := h2TreeModel()
	treeFilterPress(m, "/")
	treeFilterPress(m, strings.Split(query, "")...)
	return m
}

func treeFilterCheckRows(t *testing.T, m *Model, want string) {
	t.Helper()
	if got := h2Rows(m); got != want {
		t.Errorf("rows:\n%swant:\n%s", got, want)
	}
}

func TestTreeFilter_TypingShowsOnlyTheMatchingRows(t *testing.T) {
	m := treeFilterTyped("config")

	treeFilterCheckRows(t, m, "> 0 ConfigMap api/api-config\n")
	if m.treeNav.Cursor() != 0 {
		t.Errorf("tree nav cursor on %d, want 0", m.treeNav.Cursor())
	}
}

func TestTreeFilter_EnterKeepsTheFilterAndMovesAmongTheMatches(t *testing.T) {
	m := treeFilterTyped("api-")

	treeFilterPress(m, "enter", "j")

	treeFilterCheckRows(t, m, "  0 ConfigMap api/api-config\n> 1 Service api/api-svc\n")
	if m.state.Mode != model.ModeNormal {
		t.Errorf("mode %s, want normal", m.state.Mode)
	}
}

func TestTreeFilter_EscShowsTheWholeTreeWithTheCursorOnItsResource(t *testing.T) {
	wholeTree := strings.ReplaceAll(h2Rows(h2TreeModel()), ">", " ")
	cases := map[string][]string{
		"while typing":          {"esc"},
		"after enter":           {"enter", "esc"},
		"after moving on a row": {"enter", "j", "k", "esc"},
	}
	for name, keys := range cases {
		t.Run(name, func(t *testing.T) {
			m := treeFilterTyped("service")

			treeFilterPress(m, keys...)

			want := strings.Replace(wholeTree, "  3 Service", "> 3 Service", 1)
			treeFilterCheckRows(t, m, want)
			if m.state.Navigation.View != model.ViewTree || m.treeNav.Cursor() != 3 {
				t.Errorf("view %s with tree nav cursor on %d, want tree with 3", m.state.Navigation.View, m.treeNav.Cursor())
			}
		})
	}
}

func TestTreeFilter_ASecondEscLeavesTheTree(t *testing.T) {
	m := treeFilterTyped("service")

	treeFilterPress(m, "enter", "esc")
	m.state.Navigation.LastEscPressed = 0
	treeFilterPress(m, "esc")

	if m.state.Navigation.View != model.ViewApps {
		t.Errorf("view %s, want apps", m.state.Navigation.View)
	}
}

func TestTreeFilter_NAndNNoLongerMoveTheCursor(t *testing.T) {
	m := treeFilterTyped("api-")

	treeFilterPress(m, "enter", "n", "N", "n")

	treeFilterCheckRows(t, m, "> 0 ConfigMap api/api-config\n  1 Service api/api-svc\n")
}

func TestTreeFilter_StatusBarNamesTheFilterAndCountsItsMatches(t *testing.T) {
	cases := map[string]string{
		"api-":    "<tree:api-> [2 matches]",
		"service": "<tree:service> [1 matches]",
		"zzz":     "<tree:zzz> [no matches]",
	}
	for query, want := range cases {
		m := treeFilterTyped(query)
		treeFilterPress(m, "enter")
		if got := m.statusLeftText(); got != want {
			t.Errorf("filter %q: status %q, want %q", query, got, want)
		}
	}
}
