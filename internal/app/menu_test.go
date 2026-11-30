package app

import (
	"testing"

	"github.com/jgbrwn/cannonsmash-modern-port/internal/render"
)

func TestVisibleMenuPagesSmallWindowsWithoutChangingSelection(t *testing.T) {
	items := make([]render.MenuItem, 12)
	for i := range items {
		items[i].Label = string(rune('A' + i))
	}
	for _, test := range []struct {
		selected          int
		start, local, len int
	}{
		{0, 0, 0, 5},
		{4, 0, 4, 5},
		{5, 5, 0, 5},
		{9, 5, 4, 5},
		{10, 10, 0, 2},
		{11, 10, 1, 2},
	} {
		visible, start, local := visibleMenu(items, test.selected, 640, 400)
		if start != test.start || local != test.local || len(visible) != test.len {
			t.Errorf("selection %d: start=%d local=%d len=%d", test.selected, start, local, len(visible))
		}
		if start+local != test.selected {
			t.Errorf("selection %d maps to absolute %d", test.selected, start+local)
		}
	}
}

func TestVisibleMenuLargeWindowKeepsAllItems(t *testing.T) {
	visible, start, selected := visibleMenu(make([]render.MenuItem, 12), 7, 1280, 800)
	if len(visible) != 12 || start != 0 || selected != 7 {
		t.Fatalf("large menu unexpectedly paged: len=%d start=%d selected=%d", len(visible), start, selected)
	}
}

func TestVisibleMenuHandlesUnselectedDetailPage(t *testing.T) {
	visible, start, selected := visibleMenu(make([]render.MenuItem, 5), -1, 640, 400)
	if len(visible) != 5 || start != 0 || selected != 0 {
		t.Fatalf("invalid selection normalization: %d %d %d", len(visible), start, selected)
	}
}
