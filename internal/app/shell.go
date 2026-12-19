package app

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	topBarH        = 40
	sidebarW       = 280
	activityRailW  = 46
	inspectorRailW = 216
	cardHeaderH    = 44
)

var sidebarMotion = ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(0.25, 1, 0.5, 1)}

// resizeSidebar places a drag handle on the boundary between the sidebar and workspace.
func (a *App) resizeSidebar(c *ui.Context, pal *palette, maxWidth float32) {
	left := pal.gutter - 4
	top := pal.panelRadius
	bottom := pal.gutter + pal.panelRadius
	h := ui.Box(c.Key("sidebar-resize")).Absolute().Left(left).Top(top).
		Bottom(bottom).Width(9).Cursor(ui.CursorResizeColumn).
		Focusable().KeepFocus().FocusRing(false).Role(ui.RoleSplitter).
		Label(a.tr("Resize sidebar")).Range(240, float64(maxWidth), float64(a.prefs.SidebarWidth)).Step(10)
	setWidth := func(width float32) {
		width = min(max(width, 240), maxWidth)
		if width != a.prefs.SidebarWidth {
			a.prefs.SidebarWidth = width
			a.schedulePrefsSave()
		}
	}
	dx, _, held := h.Dragged()
	if held {
		if a.sidebarDrag == 0 {
			a.sidebarDrag = a.prefs.SidebarWidth
		}
		a.sidebarDrag += dx
		setWidth(a.sidebarDrag)
	} else {
		a.sidebarDrag = 0
	}
	if h.DoubleClicked() {
		a.sidebarDrag = 0
		setWidth(sidebarW)
	}
	h.OnShortcut(0, ui.KeyLeft, func() { setWidth(a.prefs.SidebarWidth - 10) })
	h.OnShortcut(0, ui.KeyRight, func() { setWidth(a.prefs.SidebarWidth + 10) })
	if h.Hovered() || held || h.FocusVisible() {
		color := pal.faint.Alpha(0.75)
		if held || h.FocusVisible() {
			color = pal.accent
		}
		h.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + (r.W-3)/2, Y: r.Y + (r.H-28)/2, W: 3, H: 28}, color, 1.5)
		})
	}
}

// viewTopBar draws the theme-adapted window title bar: sidebar toggle,
// connection tabs, theme-specific quick controls (command pill, breadcrumb
// omnibar, ops sparkline, companion console toggle), and window actions.
func (a *App) viewTopBar(c *ui.Context, pal *palette) {
	bar := c.TitleBar()
	h := pal.topBarH
	if bar.Height > h {
		h = bar.Height
	}
	lead := bar.Left + 8
	if lead < 12 {
		lead = 12
	}
	winW, _ := c.Size()
	row := ui.Row(c).Height(h).Shrink(0).Padding(0, 10, 0, lead).Gap(8).
		AlignItems(ui.Center).Background(pal.topbar).DragWindow()
	if pal.style != styleBento {
		row.BorderWidth(0, 0, 1, 0).BorderColor(pal.divider)
	}
	row.Children(func() {
		label := "Hide sidebar"
		if a.prefs.SidebarHidden {
			label = "Show sidebar"
		}
		iconButton(c, "toggle-sidebar", iconSidebar, a.tr(label), pal, a.toggleSidebar).
			Tooltip(a.tr(label) + " (" + shortcutKey(false, "B") + ")")

		if pal.style == styleAtelier || pal.style == styleTerminal {
			mark := "KIVRIX"
			if pal.style == styleTerminal {
				mark = "KIVRIX//" + appVersion
			}
			t := ui.Text(c, mark).FontSize(11).FontWeight(700).TextColor(pal.accent).SingleLine()
			if pal.style == styleTerminal {
				t.Font("monospace")
			}
			ui.Box(c).Width(1).Height(14).Background(pal.divider).Shrink(0)
		}

		if len(a.sessions) > 0 {
			ui.Row(c).Grow(1).MinWidth(0).Gap(4).AlignItems(ui.Center).ClipX().Children(func() {
				for i, s := range a.sessions {
					a.tab(c, pal, i, s)
				}
				iconButton(c, "tab-new", iconPlus, a.tr("New Connection"), pal, func() {
					a.stopOtherLive(-1)
					a.active = -1
					a.newConnection()
				})
			})
		} else {
			ui.Spacer(c)
		}

		s := a.cur()
		// Theme-specific signature topbar widgets on spacious windows.
		switch pal.style {
		case styleObsidian:
			if winW >= 880 {
				a.topBarPalettePill(c, pal, a.tr("Quick jump…"))
			}
		case styleBento:
			if s != nil && winW >= 920 {
				crumb := s.cfg.dbLabel(s.db)
				if s.valKey != "" {
					crumb += " › " + displayKey(s.valKey)
				}
				a.topBarPalettePill(c, pal, crumb)
			}
			if s != nil {
				tip := a.tr("Show console")
				if s.bentoDrawerOpen {
					tip = a.tr("Hide console")
				}
				btn := ui.ButtonBase(c.Key("bento-console-toggle")).Height(26).Padding(0, 8).Gap(5).
					Radius(pal.controlRadius).AlignItems(ui.Center).Label(a.tr("Console")).Tooltip(tip)
				if s.bentoDrawerOpen {
					btn.Background(pal.accentSoft).Border(1, pal.accent).TextColor(pal.accent)
				} else if btn.Hovered() {
					btn.Background(pal.rowHover).Border(1, pal.divider).TextColor(pal.text)
				} else {
					btn.Background(pal.card).Border(1, pal.divider).TextColor(pal.muted)
				}
				btn.Children(func() {
					ui.Icon(c, iconPanelBottom).Size(13, 13)
					ui.Text(c, a.tr("Console")).FontSize(11.5).FontWeight(550).SingleLine()
				})
				if btn.Clicked() {
					s.bentoDrawerOpen = !s.bentoDrawerOpen
				}
			}
		case styleTerminal:
			if s != nil && winW >= 920 {
				a.viewTerminalSparkline(c, pal, s)
			}
		}

		if s != nil {
			iconButton(c, "top-refresh", iconRefresh, a.tr("Rescan"), pal, s.rescan)
		}
		a.viewUpdateNotice(c, pal)
		iconButton(c, "prefs", iconSettings, a.tr("Preferences"), pal, a.openPreferences)
		a.windowControls(c, pal)
	})
}

func (a *App) topBarPalettePill(c *ui.Context, pal *palette, text string) {
	pill := ui.ButtonBase(c.Key("topbar-palette")).Height(26).Padding(0, 9).Gap(7).
		Radius(pal.controlRadius).AlignItems(ui.Center).MaxWidth(280).
		Background(pal.control).Border(1, pal.divider).Label(a.tr("Open command palette")).
		Tooltip(a.tr("Command palette") + " (" + shortcutKey(false, "K") + ")")
	if pill.Hovered() {
		pill.Border(1, pal.accent.Alpha(0.6))
	}
	pill.Children(func() {
		ui.Icon(c, iconSearch).Size(12, 12).TextColor(pal.faint).Shrink(0)
		t := ui.Text(c, text).FontSize(11.5).TextColor(pal.muted).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		if pal.style == styleBento {
			t.Font("monospace")
		}
		ui.Text(c, shortcutKey(false, "K")).Font("monospace").FontSize(10).TextColor(pal.faint).
			Padding(1, 4).Radius(pal.badgeRadius).Background(pal.elevated).Shrink(0)
	})
	if pill.Clicked() {
		a.togglePalette()
	}
}

func (a *App) viewTerminalSparkline(c *ui.Context, pal *palette, s *session) {
	ops := infoValue(s.statusInfo, "stats", "instantaneous_ops_per_sec")
	opsLabel := fmt.Sprintf("%d keys", s.keys.count)
	if ops != "" {
		opsLabel = ops + " ops/s"
	}
	ui.Row(c.Key("term-spark")).Height(24).Padding(0, 8).Gap(7).Radius(pal.badgeRadius).
		Background(pal.control).Border(1, pal.divider).AlignItems(ui.Center).Shrink(0).Children(func() {
		samples := s.statusHistory
		accent := pal.accent
		divider := pal.divider
		ui.Box(c).Size(52, 14).Draw(func(p *ui.Painter, r ui.Rect) {
			mid := r.Y + r.H/2
			if len(samples) < 2 {
				p.Line(r.X, mid, r.X+r.W, mid, 1, divider)
				p.Fill(ui.Rect{X: r.X + r.W - 3, Y: mid - 1.5, W: 3, H: 3}, accent, 1)
				return
			}
			peak := 1.0
			for _, sm := range samples {
				v := sm.input + sm.output + sm.clients
				if v > peak {
					peak = v
				}
			}
			step := r.W / float32(len(samples)-1)
			var path ui.Path
			for i, sm := range samples {
				v := sm.input + sm.output + sm.clients
				x := r.X + float32(i)*step
				y := r.Y + r.H - 1 - float32(v/peak)*(r.H-2)
				if i == 0 {
					path.MoveTo(x, y)
				} else {
					path.LineTo(x, y)
				}
			}
			p.StrokePath(&path, 1.4, accent)
		})
		ui.Text(c, opsLabel).Font("monospace").FontSize(10.5).FontWeight(600).TextColor(pal.accent).SingleLine()
	})
}

// viewActivityRail draws Obsidian Bench's 46px left vertical tool rail.
func (a *App) viewActivityRail(c *ui.Context, pal *palette, s *session) {
	ui.Column(c.Key("activity-rail")).Width(activityRailW).Shrink(0).Padding(8, 0).Gap(4).
		AlignItems(ui.Center).Background(pal.rail).BorderWidth(0, 1, 0, 0).BorderColor(pal.divider).
		Children(func() {
			for i, t := range workTools {
				active := s.tool == t.id
				id := t.id
				label := a.tr(t.label)
				tip := label + " (" + shortcutKey(false, fmt.Sprint(i+1)) + ")"
				btn := ui.ButtonBase(c.Key("work-"+id)).Size(34, 34).Radius(pal.controlRadius).
					Center().Label(label).Tooltip(tip).FocusRing(false)
				switch {
				case active:
					btn.Background(pal.accentSoft).TextColor(pal.accent)
					accent := pal.accent
					btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X - 6, Y: r.Y + 6, W: 2.5, H: r.H - 12}, accent, 1)
					})
				case btn.Hovered():
					btn.Background(pal.rowHover).TextColor(pal.text)
				default:
					btn.TextColor(pal.muted)
				}
				btn.Children(func() {
					ui.Icon(c, t.icon).Size(16, 16)
					if (id == "monitor" && s.monitorRunning) || (id == "pubsub" && s.pubRunning) {
						ui.Box(c).Absolute().Top(5).Right(5).Size(6, 6).Radius(3).Background(pal.success)
					}
				})
				if btn.Clicked() {
					s.setTool(id)
				}
			}
			ui.Spacer(c)
			iconButton(c, "rail-conns", iconServer, a.tr("Connections"), pal, func() {
				a.stopOtherLive(-1)
				a.active = -1
			})
		})
}

// tab is one open connection in the title bar.
func (a *App) tab(c *ui.Context, pal *palette, i int, s *session) {
	active := a.active == i
	rad := pal.controlRadius
	if pal.style == styleAtelier {
		rad = 13
	}
	t := ui.Row(c.Key("tab-"+s.id)).Height(27).Padding(0, 8).Radius(rad).Gap(5).
		AlignItems(ui.Center).Shrink(0).MaxWidth(300)
	switch {
	case active:
		t.Background(pal.card).Border(1, pal.cardBorder)
		if pal.style == styleObsidian || pal.style == styleTerminal {
			accent := pal.accent
			t.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + r.H - 2, W: max(0, r.W-8), H: 2}, accent, 1)
			})
		}
	case t.Hovered():
		t.Background(pal.rowHover)
	}
	text := pal.muted
	if active {
		text = pal.text
	}
	closed := false
	t.Children(func() {
		dot := pal.success
		switch {
		case s.statusErr:
			dot = pal.danger
		case s.scanning:
			dot = pal.warning
		}
		statusDot(c, dot)
		a.connectionBadges(c, pal, s.cfg.ConnectionOptions)
		name := ui.Text(c, s.name()).FontSize(12).FontWeight(550).TextColor(text).
			SingleLine().Ellipsis("…").MaxWidth(135).MinWidth(35).Tooltip(s.name())
		if pal.monoTitles {
			name.Font("monospace").FontSize(11.5)
		}
		b := ui.ButtonBase(c.Key("tab-close-"+s.id)).Size(16, 16).Radius(pal.badgeRadius).Center().
			Label(a.tr("Close %s", s.name())).Tooltip(a.tr("Close %s", s.name()))
		if b.Hovered() || b.Pressed() {
			b.Background(pal.rowHover).TextColor(pal.text)
		} else {
			b.TextColor(pal.faint)
		}
		b.Children(func() {
			ui.Icon(c, iconClose).Size(10, 10)
		})
		id := s.id
		if b.Clicked() {
			closed = true
		}
		b.OnClick(func() {
			if idx := a.sessionIndex(id); idx >= 0 {
				a.closeSession(idx)
			}
		})
	})
	if t.Clicked() && !closed {
		if a.active != i {
			a.stopOtherLive(i)
		}
		a.active = i
	}
}

// windowControls draws minimize, maximize and close on non-macOS platforms.
func (a *App) windowControls(c *ui.Context, pal *palette) {
	if runtime.GOOS == "darwin" || a.win == nil {
		return
	}
	ui.Row(c).Gap(2).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, 2).Children(func() {
		iconButton(c, "win-min", iconMinimize, a.tr("Minimize"), pal, a.win.Minimize)
		maximized := a.win.IsMaximized()
		glyph, label := iconMaximize, "Maximize"
		if maximized {
			glyph, label = iconRestore, "Restore"
		}
		label = a.tr(label)
		b := ui.ButtonBase(c.Key("win-max")).Size(28, 26).Radius(pal.controlRadius).Center().Label(label).Tooltip(label)
		if b.Hovered() {
			b.Background(pal.rowHover)
		}
		b.TextColor(pal.muted).Children(func() {
			ui.Icon(c, glyph).Size(14, 14)
		})
		if b.Clicked() {
			if maximized {
				a.win.Unmaximize()
			} else {
				a.win.Maximize()
			}
		}
		b = ui.ButtonBase(c.Key("win-close")).Size(28, 26).Radius(pal.controlRadius).Center().Label(a.tr("Close")).Tooltip(a.tr("Close"))
		if b.Hovered() || b.Pressed() {
			b.Background(pal.danger).TextColor(ui.Hex("#ffffff"))
		} else {
			b.TextColor(pal.muted)
		}
		b.Children(func() {
			ui.Icon(c, iconClose).Size(14, 14)
		})
		if b.Clicked() {
			a.win.Close()
		}
	})
}

// iconButton is a compact square toolbar button.
func iconButton(c *ui.Context, key string, svg *ui.SVG, label string, pal *palette, fn func()) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(28, 26).Radius(pal.controlRadius).Center().
		Label(label).Tooltip(label).Border(0, ui.Transparent)
	switch {
	case b.Pressed():
		b.Background(pal.controlDown).TextColor(pal.text)
	case b.Hovered():
		b.Background(pal.rowHover).TextColor(pal.text)
	default:
		b.TextColor(pal.muted)
	}
	b.Children(func() {
		ui.Icon(c, svg).Size(15, 15)
	})
	if b.Clicked() {
		fn()
	}
	return b
}

func helpButton(c *ui.Context, key, label, detail string, pal *palette) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(22, 22).Radius(11).Center().FontSize(12).
		Border(1, pal.divider).TextColor(pal.muted).Label(label).Tooltip(detail)
	if b.Hovered() {
		b.Background(pal.rowHover).TextColor(pal.text)
	}
	b.Children(func() {
		ui.Text(c, "?").FontWeight(600)
	})
	return b
}

// textButton is the primary/secondary/destructive action button.
func textButton(c *ui.Context, key, label string, primary, danger bool, pal *palette) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(29).Padding(0, 12).Radius(pal.controlRadius).
		AlignItems(ui.Center).Label(label)
	bg, fg := pal.control, pal.text
	border := pal.divider
	switch {
	case primary:
		bg, fg, border = pal.accent, pal.onAccent, ui.Transparent
	case danger:
		bg, fg, border = pal.danger.Alpha(0.12), pal.danger, pal.danger.Alpha(0.25)
	}
	switch {
	case b.Pressed():
		bg = bg.Mix(ui.Hex("#000000"), 0.09)
	case b.Hovered() && primary:
		bg = pal.accent.Mix(ui.Hex("#ffffff"), 0.08)
	case b.Hovered():
		bg = pal.elevated
	}
	b.Background(bg).TextColor(fg).Border(1, border)
	b.Children(func() {
		t := ui.Text(c, label).FontSize(12).FontWeight(550).SingleLine()
		if pal.monoTitles {
			t.Font("monospace").FontSize(11.5)
		}
	})
	return b
}

// smallBadge labels a connection's capabilities, such as TLS or SSH.
func smallBadge(c *ui.Context, label string, pal *palette) ui.Element {
	t := ui.Text(c, label).FontSize(10.5).FontWeight(600).TextColor(pal.muted).
		Padding(1, 5).Radius(pal.badgeRadius).Background(pal.chip).Border(1, pal.divider)
	if pal.monoTitles {
		t.Font("monospace")
	}
	return t
}

// emptyState fills a workspace area with an icon, title, detail and optional CTA.
func emptyState(c *ui.Context, pal *palette, icon *ui.SVG, title, detail, actionLabel string, action func()) {
	ui.Column(c).Grow(1).MinHeight(0).FillWidth().Center().Padding(24).Children(func() {
		ui.Box(c).Size(44, 44).Radius(pal.controlRadius + 3).Background(pal.elevated).
			Border(1, pal.divider).Center().Children(func() {
			ui.Icon(c, icon).Size(20, 20).TextColor(pal.muted)
		})
		t := ui.Text(c, title).FontSize(16).FontWeight(650).TextColor(pal.text).Margin(14, 0, 0, 0)
		if pal.monoTitles {
			t.Font("monospace")
		}
		if detail != "" {
			ui.Text(c, detail).FontSize(12.5).TextColor(pal.muted).TextAlign(ui.Center).
				MaxWidth(360).LineHeight(1.4).Margin(6, 0, 0, 0)
		}
		if action != nil && actionLabel != "" {
			ui.Row(c).Margin(14, 0, 0, 0).Children(func() {
				if textButton(c, "empty-action", actionLabel, true, false, pal).Clicked() {
					action()
				}
			})
		}
	})
}

// cardTitle is the heading strip at the top of a pane, with optional trailing actions.
func cardTitle(c *ui.Context, pal *palette, title, detail string, actions func()) {
	ui.Row(c).Height(cardHeaderH).Shrink(0).Padding(0, 14).Gap(8).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(pal.divider).Children(func() {
		t := ui.Text(c, title).FontSize(13.5).FontWeight(650).TextColor(pal.text).SingleLine()
		if pal.monoTitles {
			t.Font("monospace").FontSize(12.5)
		}
		if detail != "" {
			ui.Text(c, detail).FontSize(11.5).TextColor(pal.faint).SingleLine().Ellipsis("…")
		}
		ui.Spacer(c)
		if actions != nil {
			actions()
		}
	})
}

// sectionTag draws a compact technical pane header bar for Terminal Grid.
func sectionTag(c *ui.Context, pal *palette, index, title, right string) {
	ui.Row(c).Height(24).Shrink(0).Padding(0, 10).Gap(6).AlignItems(ui.Center).
		Background(pal.elevated).BorderWidth(0, 0, 1, 0).BorderColor(pal.divider).Children(func() {
		ui.Text(c, index+" //").Font("monospace").FontSize(10).FontWeight(650).TextColor(pal.accent).SingleLine()
		ui.Text(c, strings.ToUpper(title)).Font("monospace").FontSize(10).FontWeight(650).TextColor(pal.muted).SingleLine().Grow(1).Ellipsis("…")
		if right != "" {
			ui.Text(c, right).Font("monospace").FontSize(10).FontWeight(600).TextColor(pal.text).SingleLine()
		}
	})
}

// menuItem is one row of a popover menu.
func menuItem(c *ui.Context, pal *palette, label string, icon *ui.SVG, danger bool, fn func()) ui.Element {
	row := ui.Row(c.Key("menu-"+label)).Height(30).Padding(6, 9).Gap(8).Radius(pal.controlRadius).AlignItems(ui.Center)
	if row.Hovered() {
		row.Background(pal.rowHover)
	}
	color := pal.text
	if danger {
		color = pal.danger
	}
	row.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(pal.muted)
		ui.Text(c, label).FontSize(12.5).TextColor(color).SingleLine()
	})
	return row.OnClick(fn)
}

// formatBytes prints a byte count with a compact unit.
func formatBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
