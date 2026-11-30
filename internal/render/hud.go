package render

import (
	"fmt"
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/jgbrwn/cannonsmash-modern-port/assets"
)

type HUD struct{ regular, bold rl.Font }

type HUDState struct {
	ScoreNear, ScoreFar int
	Points              int
	NearStyle, FarStyle string
	Service             int
	Level               string
	ServeType           int
	Status              int
	FPS                 int
	Paused              bool
	GameOver            bool
	Winner              int
	BallStatus          int
	Spin                [2]float64
	Sound               bool
	Quality             int
	Camera              int
	Hint                string
	Debug               bool
	Classic             bool
}

func NewHUD() *HUD {
	h := &HUD{regular: rl.GetFontDefault(), bold: rl.GetFontDefault()}
	if data, err := assets.Read("fonts/InterimSans.ttf"); err == nil {
		h.regular = rl.LoadFontFromMemory(".ttf", data, 48, nil)
	}
	if data, err := assets.Read("fonts/InterimSans-Bold.ttf"); err == nil {
		h.bold = rl.LoadFontFromMemory(".ttf", data, 64, nil)
	}
	rl.SetTextureFilter(h.regular.Texture, rl.FilterBilinear)
	rl.SetTextureFilter(h.bold.Texture, rl.FilterBilinear)
	return h
}

func (h *HUD) Close() {
	rl.UnloadFont(h.regular)
	rl.UnloadFont(h.bold)
}

func (h *HUD) text(s string, x, y, size float32, c color.RGBA, bold bool) {
	font := h.regular
	if bold {
		font = h.bold
	}
	rl.DrawTextEx(font, s, rl.NewVector2(x, y), size, 1, c)
}

func (h *HUD) center(s string, y, size float32, c color.RGBA, bold bool) {
	font := h.regular
	if bold {
		font = h.bold
	}
	w := rl.MeasureTextEx(font, s, size, 1).X
	h.text(s, (float32(rl.GetScreenWidth())-w)/2, y, size, c, bold)
}

func panel(x, y, w, height float32) {
	rl.DrawRectangleRounded(rl.NewRectangle(x, y, w, height), .12, 8, color.RGBA{8, 16, 21, 220})
}

func (h *HUD) Draw(s HUDState) {
	w := float32(rl.GetScreenWidth())
	height := float32(rl.GetScreenHeight())
	scale := w / 1280
	if scale < .75 {
		scale = .75
	}
	// Top-left identity, intentionally quiet during a rally.
	h.text("CANNON", 30*scale, 25*scale, 18*scale, Paper, true)
	h.text("SMASH / MODERN", 30*scale, 49*scale, 11*scale, Mint, false)
	// Floating scoreboard.
	sw := 300 * scale
	x := (w - sw) / 2
	panel(x, 22*scale, sw, 87*scale)
	h.text("YOU", x+25*scale, 37*scale, 12*scale, Muted, true)
	h.text("CPU", x+sw-66*scale, 37*scale, 12*scale, Muted, true)
	h.text(fmt.Sprintf("%02d", s.ScoreNear), x+24*scale, 54*scale, 37*scale, Paper, true)
	h.text(fmt.Sprintf("%02d", s.ScoreFar), x+sw-66*scale, 54*scale, 37*scale, Paper, true)
	h.centerAt(":", x+sw/2, 65*scale, 23*scale, Muted, false)
	h.centerAt(fmt.Sprintf("%s  /  FIRST TO %d", s.Level, s.Points), x+sw/2, 94*scale, 8*scale, Muted, false)
	// Right status chips.
	h.text(fmt.Sprintf("%3d FPS", s.FPS), w-104*scale, 30*scale, 12*scale, Muted, false)
	h.text(fmt.Sprintf("Q%d  C%d", s.Quality+1, s.Camera+1), w-104*scale, 51*scale, 11*scale, Muted, false)
	if s.Debug {
		h.text("YOU  "+s.NearStyle, 30*scale, 78*scale, 10*scale, Muted, false)
		h.text("CPU  "+s.FarStyle, 30*scale, 95*scale, 10*scale, Muted, false)
	}
	if s.BallStatus == 8 && s.Service > 0 && !s.Classic {
		label := "NORMAL SERVE"
		switch s.ServeType {
		case 65537:
			label = "BACKSPIN SERVE"
		case 65538:
			label = "SIDESPIN I SERVE"
		case 65539:
			label = "SIDESPIN II SERVE"
		}
		panel(w/2-96*scale, height-113*scale, 192*scale, 25*scale)
		h.center(label, height-106*scale, 10*scale, Mint, true)
	}
	// Serve/status bottom bar.
	by := height - 77*scale
	panel(24*scale, by, 256*scale, 51*scale)
	h.text("FORM", 39*scale, by+10*scale, 9*scale, Muted, true)
	rl.DrawRectangleRounded(rl.NewRectangle(39*scale, by+30*scale, 151*scale, 6*scale), .5, 4, color.RGBA{43, 57, 60, 255})
	formColor := Mint
	if s.Status < 70 {
		formColor = Gold
	}
	rl.DrawRectangleRounded(rl.NewRectangle(39*scale, by+30*scale, 151*scale*float32(s.Status)/200, 6*scale), .5, 4, formColor)
	h.text(fmt.Sprintf("%d", s.Status), 210*scale, by+19*scale, 15*scale, Paper, true)
	if s.Hint != "" {
		h.center(s.Hint, height-63*scale, 15*scale, Paper, false)
	}
	h.text("LMB / MMB / RMB  SWING & SERVE", w-303*scale, height-67*scale, 10*scale, Muted, false)
	footer := "SPACE  SERVE TYPE     ESC  PAUSE"
	if s.Classic {
		footer = "3 BUTTON SERVE SPINS  ESC  PAUSE"
	}
	h.text(footer, w-303*scale, height-46*scale, 10*scale, Muted, false)
	if s.Debug {
		panel(w-235*scale, 83*scale, 211*scale, 94*scale)
		h.text("SIMULATION / 100 HZ", w-219*scale, 96*scale, 10*scale, Mint, true)
		h.text(fmt.Sprintf("BALL STATUS   %d", s.BallStatus), w-219*scale, 118*scale, 11*scale, Paper, false)
		h.text(fmt.Sprintf("SIDE SPIN     %+.3f", s.Spin[0]), w-219*scale, 139*scale, 11*scale, Paper, false)
		h.text(fmt.Sprintf("TOP/BACK      %+.3f", s.Spin[1]), w-219*scale, 160*scale, 11*scale, Paper, false)
	}
	if s.Paused && !s.GameOver {
		h.Overlay("PAUSED", "The rally can wait.", "ESC / ENTER  RESUME     Q  MAIN MENU")
	}
	if s.GameOver {
		title, accent := "MATCH COMPLETE", Mint
		if s.Winner > 0 {
			title = "VICTORY"
		} else {
			title, accent = "GOOD MATCH", Gold
		}
		h.Overlay(title, fmt.Sprintf("You %d  —  %d CPU", s.ScoreNear, s.ScoreFar), "ENTER  REMATCH     Q  MAIN MENU")
		h.center(accentWord(s.Winner), height*.68, 12*scale, accent, true)
	}
}

func accentWord(winner int) string {
	if winner > 0 {
		return "PRECISION. TIMING. PLACEMENT."
	}
	return "ANOTHER RALLY AWAITS."
}

func (h *HUD) centerAt(s string, x, y, size float32, c color.RGBA, bold bool) {
	font := h.regular
	if bold {
		font = h.bold
	}
	w := rl.MeasureTextEx(font, s, size, 1).X
	h.text(s, x-w/2, y, size, c, bold)
}

func (h *HUD) Overlay(title, subtitle, action string) {
	w, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	rl.DrawRectangle(0, 0, int32(w), int32(height), color.RGBA{4, 10, 14, 180})
	scale := w / 1280
	pw, ph := 560*scale, 255*scale
	x, y := (w-pw)/2, (height-ph)/2
	rl.DrawRectangleRounded(rl.NewRectangle(x, y, pw, ph), .07, 12, color.RGBA{12, 24, 29, 248})
	rl.DrawRectangle(int32(x+1), int32(y+1), 4, int32(ph-2), Mint)
	h.center(title, y+39*scale, 31*scale, Paper, true)
	h.center(subtitle, y+99*scale, 17*scale, Muted, false)
	rl.DrawLine(int32(x+65*scale), int32(y+143*scale), int32(x+pw-65*scale), int32(y+143*scale), color.RGBA{44, 61, 64, 255})
	h.center(action, y+174*scale, 11*scale, Mint, true)
	h.center("CannonSmash Modern / original simulation", y+211*scale, 9*scale, Muted, false)
}

type MenuItem struct{ Label, Detail, Key string }

type MenuLayout struct {
	Scale, Left, Top, RowStep, RowHeight float32
}

// LayoutMenu scales by both axes. A five-row setup must fit the original
// minimum 640x400 window without covering its footer or moving click targets.
func LayoutMenu(width, height float32, count int) MenuLayout {
	scale := width / 1280
	if scale < .8 {
		scale = .8
	}
	top := height * .36
	rowStep, rowHeight := 83*scale, 64*scale
	if count > 0 {
		footerSpace := 75 * scale
		available := height - top - footerSpace
		if needed := float32(count)*rowStep - (rowStep - rowHeight) + 8*scale; needed > available {
			ratio := available / needed
			rowStep *= ratio
			rowHeight *= ratio
			// Keep text readable; compact cards intentionally show less detail.
			if ratio < .82 {
				top = height * .32
			}
		}
	}
	return MenuLayout{Scale: scale, Left: width * .105, Top: top, RowStep: rowStep, RowHeight: rowHeight}
}

func (h *HUD) DrawMenu(title, eyebrow, subtitle string, items []MenuItem, selected int, footer string) int {
	w, height := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	rl.DrawRectangleGradientV(0, 0, int32(w), int32(height), color.RGBA{5, 13, 18, 90}, color.RGBA{5, 13, 18, 225})
	layout := LayoutMenu(w, height, len(items))
	scale, left := layout.Scale, layout.Left
	h.text(eyebrow, left, height*.07, 12*scale, Mint, true)
	titleSize := 52 * scale
	if height < 600 {
		titleSize *= .78
	}
	h.text(title, left, height*.07+25*scale, titleSize, Paper, true)
	subtitleY := height*.07 + 85*scale
	if height < 600 {
		// Keep the subtitle between the compact title and paged cards.
		subtitleY = layout.Top - 22*scale
	}
	h.text(subtitle, left, subtitleY, 14*scale, Muted, false)
	clicked := -1
	mouse := rl.GetMousePosition()
	for i, item := range items {
		y := layout.Top + float32(i)*layout.RowStep
		rec := rl.NewRectangle(left, y, w*.47, layout.RowHeight)
		hover := rl.CheckCollisionPointRec(mouse, rec)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			clicked = i
		}
		c := color.RGBA{14, 27, 32, 220}
		if i == selected || hover {
			c = color.RGBA{29, 53, 55, 240}
		}
		rl.DrawRectangleRounded(rec, .08, 8, c)
		if i == selected {
			indicatorHeight := min(44*scale, layout.RowHeight-8*scale)
			rl.DrawRectangle(int32(left), int32(y+(layout.RowHeight-indicatorHeight)/2), 3, int32(indicatorHeight), Mint)
		}
		if layout.RowHeight < 52*scale {
			h.text(item.Label, left+16*scale, y+8*scale, 14*scale, Paper, true)
		} else {
			h.text(item.Label, left+22*scale, y+13*scale, 18*scale, Paper, true)
			h.text(item.Detail, left+22*scale, y+39*scale, 10*scale, Muted, false)
		}
		h.text(item.Key, left+w*.47-56*scale, y+layout.RowHeight*.35, 11*scale, Mint, false)
	}
	h.text(footer, left, height-56*scale, 11*scale, Muted, false)
	h.text("AN ORIGINAL GAME, PRESERVED IN GO", left, height-33*scale, 9*scale, color.RGBA{90, 111, 112, 255}, false)
	return clicked
}

func WordTitle(s string) string { return strings.ToUpper(s) }
