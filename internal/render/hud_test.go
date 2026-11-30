package render

import "testing"

func TestMenuLayoutFitsFiveRowsAtMinimumWindow(t *testing.T) {
	l := LayoutMenu(640, 400, 5)
	lastBottom := l.Top + 4*l.RowStep + l.RowHeight
	if lastBottom > 400-60*l.Scale {
		t.Fatalf("last row bottom %.2f overlaps footer at %.2f: %+v", lastBottom, 400-60*l.Scale, l)
	}
	if l.RowHeight < 24 || l.RowStep < 28 {
		t.Fatalf("rows became unusably small: %+v", l)
	}
}

func TestMenuLayoutRetainsLargeWindowReadability(t *testing.T) {
	l := LayoutMenu(1280, 800, 5)
	if l.Scale != 1 || l.RowStep != 83 || l.RowHeight != 64 {
		t.Fatalf("baseline layout changed: %+v", l)
	}
}
