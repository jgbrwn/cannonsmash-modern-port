package app

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/internal/render"
)

// visibleMenu pages dense menus at small supported window sizes instead of
// squeezing cards into unreadable strips. Drawing and hit-testing both use
// this helper, so visible row zero always maps to the correct absolute item.
func visibleMenu(items []render.MenuItem, selected, width, height int) ([]render.MenuItem, int, int) {
	if len(items) == 0 {
		return nil, 0, 0
	}
	if selected < 0 {
		selected = 0
	}
	if selected >= len(items) {
		selected = len(items) - 1
	}
	pageSize := len(items)
	if height < 600 {
		pageSize = min(pageSize, 5)
	}
	start := (selected / pageSize) * pageSize
	end := min(start+pageSize, len(items))
	visible := append([]render.MenuItem(nil), items[start:end]...)
	if start > 0 {
		visible[0].Label = "↑  " + visible[0].Label
	}
	if end < len(items) {
		visible[len(visible)-1].Label = "↓  " + visible[len(visible)-1].Label
	}
	return visible, start, selected - start
}

func (g *Game) menuMouseHit(count, selected int) int {
	if !rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		return -1
	}
	visible, start, _ := visibleMenu(make([]render.MenuItem, count), selected, rl.GetScreenWidth(), rl.GetScreenHeight())
	if len(visible) == 0 {
		return -1
	}
	w, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	layout := render.LayoutMenu(w, height, len(visible))
	mouse := rl.GetMousePosition()
	for i := range visible {
		y := layout.Top + float32(i)*layout.RowStep
		if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(layout.Left, y, w*.47, layout.RowHeight)) {
			return start + i
		}
	}
	return -1
}

func (g *Game) drawPagedMenu(title, eyebrow, subtitle string, items []render.MenuItem, selected int, footer string) {
	visible, start, local := visibleMenu(items, selected, rl.GetScreenWidth(), rl.GetScreenHeight())
	if len(items) > len(visible) {
		footer = fmt.Sprintf("ITEMS %d–%d / %d     %s", start+1, start+len(visible), len(items), footer)
	}
	g.hud.DrawMenu(title, eyebrow, subtitle, visible, local, footer)
}
