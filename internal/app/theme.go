package app

// Kivrix native theme system: four distinct architectural themes
// (Obsidian Bench, Atelier Paper, Bento Command, Terminal Grid),
// each with calibrated light and dark semantic tokens.

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

type themeStyle string

const (
	styleObsidian themeStyle = "Obsidian"
	styleAtelier  themeStyle = "Atelier"
	styleBento    themeStyle = "Bento"
	styleTerminal themeStyle = "Terminal"
)

type themeStyleSpec struct {
	id          themeStyle
	name        string
	description string
	windowBG    string
}

var themeStyles = []themeStyleSpec{
	{
		id:          styleObsidian,
		name:        "Obsidian Bench",
		description: "Precision workbench with activity rail and telemetry footer",
		windowBG:    "light-dark(#eaeef3, #0b0d10)",
	},
	{
		id:          styleAtelier,
		name:        "Atelier Paper",
		description: "Warm editorial layout with right-side key metadata inspector",
		windowBG:    "light-dark(#efece5, #141311)",
	},
	{
		id:          styleBento,
		name:        "Bento Command",
		description: "Modular peer panes with omnibar and collapsible CLI drawer",
		windowBG:    "light-dark(#e6ecf5, #0a0f1a)",
	},
	{
		id:          styleTerminal,
		name:        "Terminal Grid",
		description: "High-density technical grid with shortcut tabs and ops sparkline",
		windowBG:    "light-dark(#f0f2f6, #08090b)",
	},
}

func normalizeStyle(raw string) themeStyle {
	switch themeStyle(strings.TrimSpace(raw)) {
	case styleAtelier:
		return styleAtelier
	case styleBento:
		return styleBento
	case styleTerminal:
		return styleTerminal
	default:
		return styleObsidian
	}
}

func styleSpec(id themeStyle) themeStyleSpec {
	for _, s := range themeStyles {
		if s.id == id {
			return s
		}
	}
	return themeStyles[0]
}

type palette struct {
	style themeStyle
	dark  bool

	canvas   ui.Color // root window background
	rail     ui.Color // activity rail / telemetry footer
	topbar   ui.Color // top window bar
	sidebar  ui.Color // left pane surface
	card     ui.Color // primary working surface
	elevated ui.Color // secondary panels, inspector headers, companion drawer

	text  ui.Color
	muted ui.Color
	faint ui.Color

	accent          ui.Color
	accentSoft      ui.Color
	onAccent        ui.Color
	secondaryAccent ui.Color
	danger          ui.Color
	warning         ui.Color
	success         ui.Color

	selection    ui.Color
	rowHover     ui.Color
	rowSelected  ui.Color
	control      ui.Color
	controlDown  ui.Color
	chip         ui.Color
	divider      ui.Color
	cardBorder   ui.Color
	shadow       ui.Color
	shadowStrong ui.Color

	panelRadius   float32
	controlRadius float32
	badgeRadius   float32
	gutter        float32
	topBarH       float32
	monoTitles    bool
}

var obsidianDark = palette{
	style:    styleObsidian,
	dark:     true,
	canvas:   ui.Hex("#0b0d10"),
	rail:     ui.Hex("#0d1014"),
	topbar:   ui.Hex("#101318"),
	sidebar:  ui.Hex("#11151b"),
	card:     ui.Hex("#151921"),
	elevated: ui.Hex("#1c222d"),

	text:  ui.Hex("#edf0f5"),
	muted: ui.Hex("#8d98aa"),
	faint: ui.Hex("#677285"),

	accent:          ui.Hex("#e5484d"),
	accentSoft:      ui.RGBA(229, 72, 77, 0.16),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#38bdf8"),
	danger:          ui.Hex("#f2555a"),
	warning:         ui.Hex("#f5a524"),
	success:         ui.Hex("#30a46c"),

	selection:    ui.RGBA(229, 72, 77, 0.24),
	rowHover:     ui.RGBA(255, 255, 255, 0.045),
	rowSelected:  ui.Hex("#1e2532"),
	control:      ui.Hex("#191e28"),
	controlDown:  ui.Hex("#232a38"),
	chip:         ui.Hex("#1c222d"),
	divider:      ui.Hex("#242b37"),
	cardBorder:   ui.Hex("#242b37"),
	shadow:       ui.RGBA(0, 0, 0, 0.28),
	shadowStrong: ui.RGBA(0, 0, 0, 0.45),

	panelRadius:   0,
	controlRadius: 5,
	badgeRadius:   4,
	gutter:        0,
	topBarH:       40,
}

var obsidianLight = palette{
	style:    styleObsidian,
	dark:     false,
	canvas:   ui.Hex("#eaeef3"),
	rail:     ui.Hex("#e4e9f0"),
	topbar:   ui.Hex("#f0f3f7"),
	sidebar:  ui.Hex("#f6f8fb"),
	card:     ui.Hex("#ffffff"),
	elevated: ui.Hex("#f2f5f9"),

	text:  ui.Hex("#11161f"),
	muted: ui.Hex("#525e70"),
	faint: ui.Hex("#6e7a8d"),

	accent:          ui.Hex("#d9383e"),
	accentSoft:      ui.RGBA(217, 56, 62, 0.11),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#0284c7"),
	danger:          ui.Hex("#dc2626"),
	warning:         ui.Hex("#b45309"),
	success:         ui.Hex("#18794e"),

	selection:    ui.RGBA(217, 56, 62, 0.18),
	rowHover:     ui.RGBA(17, 22, 31, 0.045),
	rowSelected:  ui.Hex("#e8eef7"),
	control:      ui.Hex("#ffffff"),
	controlDown:  ui.Hex("#e7ecf3"),
	chip:         ui.Hex("#edf1f7"),
	divider:      ui.Hex("#d7dde6"),
	cardBorder:   ui.Hex("#d7dde6"),
	shadow:       ui.RGBA(15, 23, 42, 0.08),
	shadowStrong: ui.RGBA(15, 23, 42, 0.16),

	panelRadius:   0,
	controlRadius: 5,
	badgeRadius:   4,
	gutter:        0,
	topBarH:       40,
}

var atelierDark = palette{
	style:    styleAtelier,
	dark:     true,
	canvas:   ui.Hex("#141311"),
	rail:     ui.Hex("#181614"),
	topbar:   ui.Hex("#181614"),
	sidebar:  ui.Hex("#1a1815"),
	card:     ui.Hex("#201d1a"),
	elevated: ui.Hex("#282420"),

	text:  ui.Hex("#f2ede4"),
	muted: ui.Hex("#a69d90"),
	faint: ui.Hex("#847b6f"),

	accent:          ui.Hex("#e86842"),
	accentSoft:      ui.RGBA(232, 104, 66, 0.16),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#5fb49c"),
	danger:          ui.Hex("#ea5d5d"),
	warning:         ui.Hex("#e6a23c"),
	success:         ui.Hex("#5fb49c"),

	selection:    ui.RGBA(232, 104, 66, 0.25),
	rowHover:     ui.RGBA(242, 237, 228, 0.05),
	rowSelected:  ui.Hex("#2c2722"),
	control:      ui.Hex("#26221e"),
	controlDown:  ui.Hex("#322c27"),
	chip:         ui.Hex("#292520"),
	divider:      ui.Hex("#322d27"),
	cardBorder:   ui.Hex("#322d27"),
	shadow:       ui.RGBA(0, 0, 0, 0.28),
	shadowStrong: ui.RGBA(0, 0, 0, 0.44),

	panelRadius:   0,
	controlRadius: 7,
	badgeRadius:   6,
	gutter:        0,
	topBarH:       44,
}

var atelierLight = palette{
	style:    styleAtelier,
	dark:     false,
	canvas:   ui.Hex("#efece5"),
	rail:     ui.Hex("#f4f1ea"),
	topbar:   ui.Hex("#f4f1ea"),
	sidebar:  ui.Hex("#f7f4ee"),
	card:     ui.Hex("#fcfbf8"),
	elevated: ui.Hex("#f3efe7"),

	text:  ui.Hex("#1c1915"),
	muted: ui.Hex("#5e564b"),
	faint: ui.Hex("#787064"),

	accent:          ui.Hex("#d44a24"),
	accentSoft:      ui.RGBA(212, 74, 36, 0.11),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#2a7b5c"),
	danger:          ui.Hex("#c9372c"),
	warning:         ui.Hex("#b4690e"),
	success:         ui.Hex("#2a7b5c"),

	selection:    ui.RGBA(212, 74, 36, 0.18),
	rowHover:     ui.RGBA(28, 25, 21, 0.045),
	rowSelected:  ui.Hex("#eae5db"),
	control:      ui.Hex("#f2efe8"),
	controlDown:  ui.Hex("#e7e2d7"),
	chip:         ui.Hex("#ede8de"),
	divider:      ui.Hex("#dfd9cd"),
	cardBorder:   ui.Hex("#dfd9cd"),
	shadow:       ui.RGBA(28, 25, 21, 0.08),
	shadowStrong: ui.RGBA(28, 25, 21, 0.16),

	panelRadius:   0,
	controlRadius: 7,
	badgeRadius:   6,
	gutter:        0,
	topBarH:       44,
}

var bentoDark = palette{
	style:    styleBento,
	dark:     true,
	canvas:   ui.Hex("#0a0f1a"),
	rail:     ui.Hex("#0e1525"),
	topbar:   ui.Hex("#0a0f1a"),
	sidebar:  ui.Hex("#11192b"),
	card:     ui.Hex("#11192b"),
	elevated: ui.Hex("#18233a"),

	text:  ui.Hex("#ecf2ff"),
	muted: ui.Hex("#8da0c2"),
	faint: ui.Hex("#6b7fa3"),

	accent:          ui.Hex("#3b82f6"),
	accentSoft:      ui.RGBA(59, 130, 246, 0.18),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#10b981"),
	danger:          ui.Hex("#f43f5e"),
	warning:         ui.Hex("#f59e0b"),
	success:         ui.Hex("#10b981"),

	selection:    ui.RGBA(59, 130, 246, 0.26),
	rowHover:     ui.RGBA(236, 242, 255, 0.05),
	rowSelected:  ui.Hex("#1b2a47"),
	control:      ui.Hex("#172136"),
	controlDown:  ui.Hex("#202f4d"),
	chip:         ui.Hex("#18233a"),
	divider:      ui.Hex("#22314f"),
	cardBorder:   ui.Hex("#22314f"),
	shadow:       ui.RGBA(0, 0, 0, 0.30),
	shadowStrong: ui.RGBA(0, 0, 0, 0.48),

	panelRadius:   10,
	controlRadius: 7,
	badgeRadius:   5,
	gutter:        8,
	topBarH:       44,
}

var bentoLight = palette{
	style:    styleBento,
	dark:     false,
	canvas:   ui.Hex("#e6ecf5"),
	rail:     ui.Hex("#eef2f8"),
	topbar:   ui.Hex("#e6ecf5"),
	sidebar:  ui.Hex("#ffffff"),
	card:     ui.Hex("#ffffff"),
	elevated: ui.Hex("#f5f8fc"),

	text:  ui.Hex("#0f172a"),
	muted: ui.Hex("#4b5d77"),
	faint: ui.Hex("#697b95"),

	accent:          ui.Hex("#2563eb"),
	accentSoft:      ui.RGBA(37, 99, 235, 0.11),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#059669"),
	danger:          ui.Hex("#e11d48"),
	warning:         ui.Hex("#d97706"),
	success:         ui.Hex("#059669"),

	selection:    ui.RGBA(37, 99, 235, 0.18),
	rowHover:     ui.RGBA(15, 23, 42, 0.045),
	rowSelected:  ui.Hex("#e8f0fe"),
	control:      ui.Hex("#f1f5fa"),
	controlDown:  ui.Hex("#e2eaf4"),
	chip:         ui.Hex("#eef3fa"),
	divider:      ui.Hex("#d1dceb"),
	cardBorder:   ui.Hex("#d1dceb"),
	shadow:       ui.RGBA(15, 23, 42, 0.08),
	shadowStrong: ui.RGBA(15, 23, 42, 0.15),

	panelRadius:   10,
	controlRadius: 7,
	badgeRadius:   5,
	gutter:        8,
	topBarH:       44,
}

var terminalDark = palette{
	style:    styleTerminal,
	dark:     true,
	canvas:   ui.Hex("#08090b"),
	rail:     ui.Hex("#0b0c0f"),
	topbar:   ui.Hex("#0c0d11"),
	sidebar:  ui.Hex("#0e1014"),
	card:     ui.Hex("#0b0c0f"),
	elevated: ui.Hex("#14171d"),

	text:  ui.Hex("#f1f3f5"),
	muted: ui.Hex("#8a93a2"),
	faint: ui.Hex("#67707f"),

	accent:          ui.Hex("#22c55e"),
	accentSoft:      ui.RGBA(34, 197, 94, 0.14),
	onAccent:        ui.Hex("#051a0c"),
	secondaryAccent: ui.Hex("#f59e0b"),
	danger:          ui.Hex("#ef4444"),
	warning:         ui.Hex("#f59e0b"),
	success:         ui.Hex("#22c55e"),

	selection:    ui.RGBA(34, 197, 94, 0.22),
	rowHover:     ui.RGBA(241, 243, 245, 0.045),
	rowSelected:  ui.Hex("#171c22"),
	control:      ui.Hex("#12151b"),
	controlDown:  ui.Hex("#1c212b"),
	chip:         ui.Hex("#151920"),
	divider:      ui.Hex("#232730"),
	cardBorder:   ui.Hex("#232730"),
	shadow:       ui.RGBA(0, 0, 0, 0.34),
	shadowStrong: ui.RGBA(0, 0, 0, 0.52),

	panelRadius:   2,
	controlRadius: 2,
	badgeRadius:   2,
	gutter:        0,
	topBarH:       40,
	monoTitles:    true,
}

var terminalLight = palette{
	style:    styleTerminal,
	dark:     false,
	canvas:   ui.Hex("#f0f2f6"),
	rail:     ui.Hex("#f3f5f8"),
	topbar:   ui.Hex("#eceff4"),
	sidebar:  ui.Hex("#f8f9fb"),
	card:     ui.Hex("#ffffff"),
	elevated: ui.Hex("#f3f5f9"),

	text:  ui.Hex("#0c0e12"),
	muted: ui.Hex("#475161"),
	faint: ui.Hex("#667084"),

	accent:          ui.Hex("#15803d"),
	accentSoft:      ui.RGBA(21, 128, 61, 0.11),
	onAccent:        ui.Hex("#ffffff"),
	secondaryAccent: ui.Hex("#b45309"),
	danger:          ui.Hex("#dc2626"),
	warning:         ui.Hex("#b45309"),
	success:         ui.Hex("#15803d"),

	selection:    ui.RGBA(21, 128, 61, 0.16),
	rowHover:     ui.RGBA(12, 14, 18, 0.045),
	rowSelected:  ui.Hex("#e8edf5"),
	control:      ui.Hex("#ffffff"),
	controlDown:  ui.Hex("#e6eaf1"),
	chip:         ui.Hex("#eceff5"),
	divider:      ui.Hex("#c9d0dc"),
	cardBorder:   ui.Hex("#c9d0dc"),
	shadow:       ui.RGBA(12, 14, 18, 0.08),
	shadowStrong: ui.RGBA(12, 14, 18, 0.16),

	panelRadius:   2,
	controlRadius: 2,
	badgeRadius:   2,
	gutter:        0,
	topBarH:       40,
	monoTitles:    true,
}

func stylePalette(style themeStyle, dark bool) palette {
	switch normalizeStyle(string(style)) {
	case styleAtelier:
		if dark {
			return atelierDark
		}
		return atelierLight
	case styleBento:
		if dark {
			return bentoDark
		}
		return bentoLight
	case styleTerminal:
		if dark {
			return terminalDark
		}
		return terminalLight
	default:
		if dark {
			return obsidianDark
		}
		return obsidianLight
	}
}

// accentColors are per-connection profile badge colors.
var accentColors = map[string]struct{ light, dark ui.Color }{
	"Blue":   {ui.Hex("#2563eb"), ui.Hex("#60a5fa")},
	"Violet": {ui.Hex("#7c3aed"), ui.Hex("#a78bfa")},
	"Green":  {ui.Hex("#15803d"), ui.Hex("#34d399")},
	"Orange": {ui.Hex("#d97706"), ui.Hex("#fbbf24")},
	"Red":    {ui.Hex("#dc2626"), ui.Hex("#f87171")},
	"Pink":   {ui.Hex("#db2777"), ui.Hex("#f472b6")},
}

func accentColor(name string, dark bool) ui.Color {
	if a, ok := accentColors[name]; ok {
		if dark {
			return a.dark
		}
		return a.light
	}
	if dark {
		return obsidianDark.accent
	}
	return obsidianLight.accent
}

// kivrixTheme maps the active Kivrix palette to MyGo's base widget theme.
func kivrixTheme(c *ui.Context, pal *palette) *ui.Theme {
	t := *c.Theme()
	t.Dark = pal.dark
	t.Background = pal.card
	t.Text = pal.text
	t.TextMuted = pal.muted
	t.Accent = pal.accent
	t.AccentText = pal.onAccent
	t.AccentHover = pal.accent.Mix(ui.Hex("#ffffff"), 0.08)
	t.AccentPressed = pal.accent.Mix(ui.Hex("#000000"), 0.1)
	t.Danger = pal.danger
	t.Warning = pal.warning
	t.Success = pal.success
	t.Selection = pal.selection
	t.Focus = pal.accent.Alpha(0.65)
	t.Border = pal.divider
	t.Surface = pal.control
	t.SurfaceHover = pal.elevated
	t.SurfacePressed = pal.controlDown
	t.Inverse = pal.text
	t.InverseText = pal.card
	t.Scrollbar = pal.faint.Alpha(0.55)
	t.Radius = pal.controlRadius
	t.Spacing = 4
	t.FontSize = 13
	return &t
}

// backdrop paints the window's opaque canvas color for the active theme.
func (a *App) backdrop(c *ui.Context, pal *palette) {
	c.Root().Background(pal.canvas)
}

// windowBackgroundColor returns the native light-dark CSS color for the active style.
func (a *App) windowBackgroundColor() string {
	return styleSpec(normalizeStyle(a.prefs.Style)).windowBG
}

// surfacePanel styles a Bento module card or an edge-to-edge workspace pane.
func surfacePanel(e ui.Element, pal *palette, bg ui.Color) ui.Element {
	e.Background(bg)
	if pal.style == styleBento {
		return e.Radius(pal.panelRadius).Border(1, pal.cardBorder).Clip()
	}
	return e.Clip()
}

// selectedRow marks an active navigation or list row with a crisp left accent indicator.
func selectedRow(e ui.Element, pal *palette) ui.Element {
	e.Background(pal.rowSelected)
	accent := pal.accent
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		barW := float32(2)
		pad := float32(5)
		if pal.style == styleTerminal {
			pad = 2
		}
		h := r.H - pad*2
		if h > 2 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y + pad, W: barW, H: h}, accent, 1)
		}
	})
	return e
}

// typeColor is the semantic color of each Redis data type.
func typeColor(typ string, pal *palette) ui.Color {
	switch strings.ToLower(typ) {
	case "string":
		if pal.dark {
			return ui.Hex("#a78bfa")
		}
		return ui.Hex("#7c3aed")
	case "hash":
		if pal.dark {
			return ui.Hex("#60a5fa")
		}
		return ui.Hex("#2563eb")
	case "list":
		if pal.dark {
			return ui.Hex("#34d399")
		}
		return ui.Hex("#059669")
	case "set":
		if pal.dark {
			return ui.Hex("#fbbf24")
		}
		return ui.Hex("#d97706")
	case "zset":
		if pal.dark {
			return ui.Hex("#f87171")
		}
		return ui.Hex("#dc2626")
	case "stream":
		if pal.dark {
			return ui.Hex("#f472b6")
		}
		return ui.Hex("#db2777")
	case "json", "rejson":
		if pal.dark {
			return ui.Hex("#38bdf8")
		}
		return ui.Hex("#0284c7")
	case "none":
		return pal.faint
	default:
		return pal.muted
	}
}

func shortTypeCode(typ string) string {
	switch strings.ToLower(typ) {
	case "string":
		return "STR"
	case "hash":
		return "HSH"
	case "list":
		return "LST"
	case "set":
		return "SET"
	case "zset":
		return "ZST"
	case "stream":
		return "STM"
	case "json", "rejson":
		return "JSN"
	default:
		return strings.ToUpper(typ)
	}
}

func typeTag(c *ui.Context, typ string, pal *palette) ui.Element {
	color := typeColor(typ, pal)
	return ui.Row(c).Height(20).Padding(0, 7).Gap(5).Radius(pal.badgeRadius).
		Background(color.Alpha(0.14)).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(5, 5).Radius(2.5).Background(color)
		txt := ui.Text(c, strings.ToUpper(typ)).FontSize(10).FontWeight(650).TextColor(color)
		if pal.monoTitles {
			txt.Font("monospace")
		}
	})
}

func statusDot(c *ui.Context, color ui.Color) ui.Element {
	return ui.Box(c).Size(6, 6).Radius(3).Background(color)
}
