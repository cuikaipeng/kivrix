package app

// Preferences, keyboard shortcuts and the command palette.

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func (a *App) openPreferences() {
	a.paletteOpen = false
	a.prefsOpen = true
	a.decoderEdit = false
	a.decoderErr = ""
	// Tests render settingsView without a native window.
	if a.win == nil {
		return
	}
	a.win.Invalidate()
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		a.settingsWin.Invalidate()
		return
	}
	opts := mygo.WindowOptions{
		Title: a.tr("Settings"), Width: 820, Height: 620, MinWidth: 700, MinHeight: 480,
		StateKey: "settings", Vibrancy: mygo.VibrancyNone,
		BackgroundColor: a.windowBackgroundColor(),
		Content:         ui.View(a.settingsView),
	}
	if runtime.GOOS == "darwin" {
		opts = framed(opts)
	}
	a.settingsWin = mygo.NewWindow(opts)
	a.settingsWin.OnClosed(func() {
		a.settingsWin = nil
		a.prefsOpen = false
	})
}

func (a *App) openPalette() {
	if a.settingsWin != nil {
		a.settingsWin.Close()
	}
	a.prefsOpen = false
	a.paletteOpen = true
	a.paletteQuery = ""
	a.paletteIndex = 0
	a.paletteReveal = true
}

func (a *App) togglePalette() {
	if a.paletteOpen {
		a.paletteOpen = false
		return
	}
	a.openPalette()
}

func (a *App) applyLocale() {
	a.prefs.Language = normalizeLanguage(a.prefs.Language)
	tag := a.prefs.Language
	if tag == "system" {
		tag = ""
	}
	mygo.App.SetLocale(tag)
	mygo.App.SetMenu(a.applicationMenu())
}

func (a *App) savePrefs() {
	for _, s := range a.sessions {
		s.autoEvery = a.prefs.refreshInterval()
	}
	// Appearance and language changes also affect the main window, which
	// is a separate window from Settings. Repaint it now instead of when
	// Settings closes.
	if a.win != nil {
		a.applyTheme()
		a.applyLocale()
		a.win.Invalidate()
	}
	if a.settingsWin != nil {
		a.settingsWin.Invalidate()
	}
	if a.prefsPath == "" {
		return
	}
	if err := savePreferences(a.prefsPath, a.prefs); err != nil {
		a.setStatusErr(err)
	}
}

const (
	settingsGeneral = iota
	settingsAppearance
	settingsDecoders
	settingsShortcuts
)

var settingsPages = []struct {
	tab   int
	label string
	icon  *ui.SVG
}{
	{settingsGeneral, "General", iconSettings},
	{settingsAppearance, "Appearance", iconPalette},
	{settingsDecoders, "Decoders", iconBraces},
	{settingsShortcuts, "Shortcuts", iconKeyboard},
}

// settingsView is the Settings window's content, styled with the active theme.
func (a *App) settingsView(c *ui.Context) {
	if !a.prefsOpen {
		return
	}
	pal := a.paletteFor(c)
	c.SetTheme(kivrixTheme(c, pal))
	a.backdrop(c, pal)
	top := float32(12)
	if runtime.GOOS == "darwin" {
		top = pal.topBarH + 6
	}
	root := ui.Row(c).Fill().AlignItems(ui.Stretch)
	if pal.style == styleBento {
		root.Padding(pal.gutter).Gap(pal.gutter)
	}
	root.Children(func() {
		navWrap := ui.Column(c).Width(206).Shrink(0)
		if pal.style == styleBento {
			surfacePanel(navWrap, pal, pal.sidebar)
		} else {
			navWrap.Background(pal.sidebar).BorderWidth(0, 1, 0, 0).BorderColor(pal.divider)
		}
		navWrap.Padding(top, 10, 12, 10).Gap(3).Children(func() {
			if pal.style == styleTerminal {
				ui.Text(c, "01 // SETTINGS").Font("monospace").FontSize(10).FontWeight(650).
					TextColor(pal.accent).Padding(0, 8, 6, 8)
			}
			for _, page := range settingsPages {
				a.settingsNav(c, pal, page.tab, a.tr(page.label), page.icon)
			}
		})
		card := surfacePanel(ui.Column(c).Grow(1).MinWidth(0), pal, pal.card)
		card.Children(func() {
			title := a.tr("General")
			for _, page := range settingsPages {
				if page.tab == a.prefsTab {
					title = a.tr(page.label)
				}
			}
			ui.Row(c).Height(52).Shrink(0).Padding(0, 20).Gap(8).AlignItems(ui.Center).
				BorderWidth(0, 0, 1, 0).BorderColor(pal.divider).Children(func() {
				t := ui.Text(c, title).FontSize(16).FontWeight(650).TextColor(pal.text)
				if pal.monoTitles {
					t.Font("monospace").FontSize(14.5)
				}
			})
			ui.Scroll(c).Grow(1).MinHeight(0).Padding(16, 20, 20, 20).Children(func() {
				ui.Column(c).Gap(18).Children(func() {
					switch a.prefsTab {
					case settingsAppearance:
						a.viewAppearancePreferences(c, pal)
					case settingsDecoders:
						a.viewDecoderPreferences(c, pal)
					case settingsShortcuts:
						a.viewShortcutPreferences(c, pal)
					default:
						a.viewGeneralPreferences(c, pal)
					}
				})
			})
		})
	})
}

func (a *App) settingsNav(c *ui.Context, pal *palette, tab int, label string, icon *ui.SVG) {
	selected := a.prefsTab == tab
	row := ui.Row(c.Key(fmt.Sprintf("pref-nav-%d", tab))).Height(32).Padding(0, 10).Gap(9).
		Radius(pal.controlRadius).AlignItems(ui.Center).FocusRing(false)
	switch {
	case selected:
		selectedRow(row, pal)
	case row.Hovered():
		row.Background(pal.rowHover)
	}
	row.Children(func() {
		iconColor := pal.muted
		if selected {
			iconColor = pal.accent
		}
		ui.Icon(c, icon).Size(14, 14).TextColor(iconColor)
		t := ui.Text(c, label).FontSize(13).TextColor(pal.text).SingleLine()
		if selected {
			t.FontWeight(600)
		}
	})
	if row.Clicked() && !selected {
		a.prefsTab = tab
		a.decoderEdit = false
	}
}

var prefGroupRows int

func (a *App) prefGroup(c *ui.Context, pal *palette, title string, fn func()) {
	ui.Column(c).Gap(7).Children(func() {
		if title != "" {
			lbl := ui.Text(c, a.tr(title)).FontSize(11).FontWeight(650).TextColor(pal.muted).Padding(0, 2)
			if pal.monoTitles {
				lbl.Font("monospace")
			}
		}
		prefGroupRows = 0
		ui.Column(c).Radius(pal.controlRadius + 2).Background(pal.elevated).
			Border(1, pal.cardBorder).Padding(2, 14).Children(fn)
	})
}

func (a *App) prefRow(c *ui.Context, pal *palette, label, detail string, control func()) {
	if prefGroupRows > 0 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.divider)
	}
	prefGroupRows++
	ui.Row(c.Key("pref-row-"+label)).Padding(10, 0).Gap(14).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, a.tr(label)).FontSize(12.5).TextColor(pal.text)
			if detail != "" {
				ui.Text(c, a.tr(detail)).FontSize(10.5).TextColor(pal.muted).LineHeight(1.3)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

func (a *App) prefSwitch(c *ui.Context, pal *palette, label string, on *bool, changed func()) {
	if prefGroupRows > 0 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.divider)
	}
	prefGroupRows++
	sw := ui.SwitchBase(c.Key("switch-"+label), on).Padding(10, 0).Gap(14).
		AlignItems(ui.Center).Label(a.tr(label)).FocusRing(false)
	sw.Children(func() {
		ui.Text(c, a.tr(label)).FontSize(12.5).TextColor(pal.text).Grow(1).MinWidth(0)
		color := pal.divider
		if *on {
			color = pal.accent
		}
		trackRad := float32(11)
		knobRad := float32(9)
		if pal.style == styleTerminal {
			trackRad, knobRad = 2, 1.5
		}
		track := ui.Box(c).Size(38, 22).Radius(trackRad).Padding(2).Shrink(0).Background(color)
		if sw.FocusVisible() {
			track.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.FocusRing(r, [4]float32{trackRad, trackRad, trackRad, trackRad})
			})
		}
		track.Children(func() {
			x := float32(0)
			if *on {
				x = 16
			}
			knobColor := ui.Hex("#ffffff")
			if *on && pal.style == styleTerminal && pal.dark {
				knobColor = pal.onAccent
			}
			ui.Box(c).Size(18, 18).Radius(knobRad).Background(knobColor).Translate(x, 0)
		})
	})
	sw.OnChange(changed)
}

func (a *App) prefSegmented(c *ui.Context, pal *palette, key string, value *string, ids, labels []string) {
	i := 0
	for n := range ids {
		if ids[n] == *value {
			i = n
			break
		}
	}
	seg := ui.SegmentedBase(c.Key(key), &i, len(labels))
	seg.Track.Height(28).Padding(2).Radius(pal.controlRadius + 1).
		Background(pal.control).Border(1, pal.divider).AlignItems(ui.Center).Children(func() {
		for n, label := range labels {
			part := seg.Segment(n).FillHeight().Padding(0, 12).Radius(pal.controlRadius).Center()
			fg := pal.muted
			if n == i {
				part.Background(pal.accent)
				fg = pal.onAccent
			} else if part.Hovered() {
				part.Background(pal.rowHover)
				fg = pal.text
			}
			part.Children(func() {
				ui.Text(c, a.tr(label)).FontSize(12).FontWeight(550).SingleLine().TextColor(fg)
			})
		}
	})
	seg.Track.OnChange(func() {
		*value = ids[i]
		a.savePrefs()
	})
}

func (a *App) prefPopup(c *ui.Context, pal *palette, key string, value *string, options []string, width float32, labels ...func(string) string) {
	label := func(value string) string { return a.tr(value) }
	if len(labels) > 0 {
		label = labels[0]
	}
	before := *value
	sel := ui.SelectBase(c.Key(key), value)
	trig := sel.Trigger.MaxWidth(width)
	trig.Height(28).Padding(0, 8, 0, 10).Gap(6).Radius(pal.controlRadius).AlignItems(ui.Center).
		Background(pal.control).Border(1, pal.divider)
	if sel.Open() || trig.Hovered() {
		trig.Border(1, pal.accent.Alpha(0.7))
	}
	trig.Children(func() {
		ui.Text(c, label(*value)).FontSize(12).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		ui.Icon(c, iconUpDown).Size(13, 13).TextColor(pal.muted).Shrink(0)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Radius(pal.controlRadius + 2).Background(pal.card).Border(1, pal.cardBorder).
			Shadow(0, 8, 24, -8, pal.shadowStrong)
		ui.Scroll(c).MaxHeight(280).Children(func() {
			ui.Column(c).Children(func() {
				for _, opt := range options {
					item := sel.Item(opt).Height(26).Padding(0, 8).Gap(8).Radius(pal.badgeRadius).AlignItems(ui.Center)
					if opt == *value {
						item.Background(pal.rowSelected)
					} else if item.Hovered() {
						item.Background(pal.rowHover)
					}
					item.Children(func() {
						if opt == *value {
							ui.Icon(c, iconCheck).Size(12, 12).TextColor(pal.accent)
						} else {
							ui.Box(c).Size(12, 12)
						}
						ui.Text(c, label(opt)).FontSize(12).TextColor(pal.text).SingleLine()
					})
				}
			})
		})
	})
	if *value != before {
		a.savePrefs()
	}
}

func (a *App) viewGeneralPreferences(c *ui.Context, pal *palette) {
	a.prefGroup(c, pal, "Updates", func() {
		a.prefSwitch(c, pal, "Check for updates on launch", &a.prefs.CheckUpdates, a.savePrefs)
		a.prefRow(c, pal, "Version", appVersion, func() {
			label := a.tr("Check for updates")
			if a.updateChecking {
				label = a.tr("Checking…")
			}
			if textButton(c, "prefs-update", label, false, false, pal).Disabled(a.updateChecking || a.updateDownloading || a.updateReady).Clicked() {
				a.checkUpdates()
			}
			if label, action := a.updateAction(); label != "" {
				textButton(c, "prefs-download", label, true, false, pal).Disabled(action == nil).OnClick(action)
			}
		})
	})
	if a.updateStatus.key != "" {
		color := pal.muted
		if a.updateErr != "" {
			color = pal.danger
		}
		ui.Text(c, a.updateStatus.text(a)).FontSize(11).TextColor(color).LineHeight(1.4)
	}
	a.prefGroup(c, pal, "Startup", func() {
		a.prefRow(c, pal, "Open on launch", "", func() {
			a.prefPopup(c, pal, "startup", &a.prefs.Startup, []string{"Connection list", "Last session"}, 180)
		})
	})
	a.prefGroup(c, pal, "Defaults", func() {
		a.prefRow(c, pal, "Default format", "", func() {
			a.prefPopup(c, pal, "default-format", &a.prefs.DefaultFormat, valueFormats, 165)
		})
		a.prefRow(c, pal, "Default decode", "", func() {
			a.prefPopup(c, pal, "default-decode", &a.prefs.DefaultDecode, a.decodeChoices(), 180)
		})
	})
	a.viewBehaviorPreferences(c, pal)
}

func (a *App) viewAppearancePreferences(c *ui.Context, pal *palette) {
	a.prefGroup(c, pal, "", func() {
		a.prefRow(c, pal, "Appearance", "", func() {
			a.prefSegmented(c, pal, "theme", &a.prefs.Theme,
				[]string{"System", "Light", "Dark"},
				[]string{"Follow System", "Light", "Dark"})
		})
		a.prefRow(c, pal, "Language", "", func() {
			a.prefPopup(c, pal, "language", &a.prefs.Language, languageOptions(), 170, a.languageLabel)
		})
	})
	ui.Column(c).Gap(10).Children(func() {
		lbl := ui.Text(c, a.tr("Theme style")).FontSize(11).FontWeight(650).TextColor(pal.muted).Padding(0, 2)
		if pal.monoTitles {
			lbl.Font("monospace")
		}
		ui.Row(c).Gap(12).Wrap().Children(func() {
			for _, spec := range themeStyles {
				a.appearanceStyleCard(c, pal, spec)
			}
		})
	})
}

func (a *App) appearanceStyleCard(c *ui.Context, pal *palette, spec themeStyleSpec) {
	selected := normalizeStyle(a.prefs.Style) == spec.id
	preview := stylePalette(spec.id, pal.dark)
	name := a.tr(spec.name)
	desc := a.tr(spec.description)

	card := ui.ButtonBase(c.Key("style-" + string(spec.id))).Column().Width(256).Padding(10).Gap(8).
		Radius(pal.controlRadius + 2).Background(pal.elevated).Label(name).AlignItems(ui.Stretch)
	switch {
	case selected:
		card.Border(1.5, pal.accent)
	case card.Hovered():
		card.Border(1, pal.muted)
	default:
		card.Border(1, pal.cardBorder)
	}
	card.Children(func() {
		// Mini schematic preview of the theme's real layout & colors.
		box := ui.Box(c).Height(96).Radius(preview.controlRadius + 1).
			Background(preview.canvas).Border(1, preview.divider).Clip()
		box.Draw(func(p *ui.Painter, r ui.Rect) {
			r = ui.Rect{X: r.X + 1, Y: r.Y + 1, W: max(0, r.W-2), H: max(0, r.H-2)}
			switch spec.id {
			case styleObsidian:
				// Topbar
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 14}, preview.topbar, 0)
				p.Line(r.X, r.Y+14, r.X+r.W, r.Y+14, 1, preview.divider)
				// Left activity rail
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 14, W: 16, H: r.H - 26}, preview.rail, 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 20, W: 2.5, H: 10}, preview.accent, 1)
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 21, W: 8, H: 8}, preview.accentSoft, 2)
				p.Line(r.X+16, r.Y+14, r.X+16, r.Y+r.H-12, 1, preview.divider)
				// Sidebar
				p.Fill(ui.Rect{X: r.X + 16, Y: r.Y + 14, W: 54, H: r.H - 26}, preview.sidebar, 0)
				p.Fill(ui.Rect{X: r.X + 20, Y: r.Y + 22, W: 44, H: 9}, preview.rowSelected, 2)
				p.Fill(ui.Rect{X: r.X + 20, Y: r.Y + 35, W: 36, H: 5}, preview.muted.Alpha(0.35), 1.5)
				p.Fill(ui.Rect{X: r.X + 20, Y: r.Y + 44, W: 40, H: 5}, preview.muted.Alpha(0.25), 1.5)
				p.Line(r.X+70, r.Y+14, r.X+70, r.Y+r.H-12, 1, preview.divider)
				// Main editor pane
				p.Fill(ui.Rect{X: r.X + 70, Y: r.Y + 14, W: r.W - 70, H: r.H - 26}, preview.card, 0)
				p.Fill(ui.Rect{X: r.X + 78, Y: r.Y + 22, W: 34, H: 7}, preview.accent, 2)
				p.Fill(ui.Rect{X: r.X + 78, Y: r.Y + 36, W: 95, H: 5}, preview.muted.Alpha(0.35), 1.5)
				p.Fill(ui.Rect{X: r.X + 78, Y: r.Y + 46, W: 76, H: 5}, preview.secondaryAccent.Alpha(0.55), 1.5)
				p.Fill(ui.Rect{X: r.X + 78, Y: r.Y + 56, W: 88, H: 5}, preview.muted.Alpha(0.28), 1.5)
				// Bottom telemetry bar
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 12, W: r.W, H: 12}, preview.rail, 0)
				p.Line(r.X, r.Y+r.H-12, r.X+r.W, r.Y+r.H-12, 1, preview.divider)
				p.Fill(ui.Rect{X: r.X + 6, Y: r.Y + r.H - 8, W: 4, H: 4}, preview.success, 2)
			case styleAtelier:
				// Warm topbar + segmented pill
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 16}, preview.topbar, 0)
				p.Fill(ui.Rect{X: r.X + r.W/2 - 30, Y: r.Y + 4, W: 60, H: 8}, preview.control, 4)
				p.Fill(ui.Rect{X: r.X + r.W/2 - 28, Y: r.Y + 5, W: 20, H: 6}, preview.card, 3)
				p.Line(r.X, r.Y+16, r.X+r.W, r.Y+16, 1, preview.divider)
				// Left tree
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 16, W: 52, H: r.H - 16}, preview.sidebar, 0)
				p.Fill(ui.Rect{X: r.X + 5, Y: r.Y + 24, W: 40, H: 8}, preview.rowSelected, 3)
				p.Fill(ui.Rect{X: r.X + 5, Y: r.Y + 36, W: 32, H: 5}, preview.muted.Alpha(0.35), 1.5)
				p.Line(r.X+52, r.Y+16, r.X+52, r.Y+r.H, 1, preview.divider)
				// Center payload canvas
				p.Fill(ui.Rect{X: r.X + 52, Y: r.Y + 16, W: r.W - 108, H: r.H - 16}, preview.card, 0)
				p.Fill(ui.Rect{X: r.X + 60, Y: r.Y + 26, W: 64, H: 6}, preview.text.Alpha(0.6), 1.5)
				p.Fill(ui.Rect{X: r.X + 60, Y: r.Y + 38, W: 76, H: 5}, preview.muted.Alpha(0.32), 1.5)
				p.Fill(ui.Rect{X: r.X + 60, Y: r.Y + 48, W: 58, H: 5}, preview.muted.Alpha(0.24), 1.5)
				// Right metadata inspector rail + TTL bar
				ix := r.X + r.W - 56
				p.Fill(ui.Rect{X: ix, Y: r.Y + 16, W: 56, H: r.H - 16}, preview.sidebar, 0)
				p.Line(ix, r.Y+16, ix, r.Y+r.H, 1, preview.divider)
				p.Fill(ui.Rect{X: ix + 7, Y: r.Y + 26, W: 42, H: 5}, preview.control, 2.5)
				p.Fill(ui.Rect{X: ix + 7, Y: r.Y + 26, W: 28, H: 5}, preview.accent, 2.5)
				p.Fill(ui.Rect{X: ix + 7, Y: r.Y + 38, W: 42, H: 10}, preview.control, 3)
				p.Fill(ui.Rect{X: ix + 7, Y: r.Y + 52, W: 42, H: 10}, preview.control, 3)
			case styleBento:
				// Centered omnibar pill on top canvas
				p.Fill(ui.Rect{X: r.X + r.W/2 - 36, Y: r.Y + 5, W: 72, H: 9}, preview.card, 4)
				// Left peer Bento card
				p.Fill(ui.Rect{X: r.X + 6, Y: r.Y + 18, W: 56, H: r.H - 24}, preview.sidebar, 6)
				p.Fill(ui.Rect{X: r.X + 11, Y: r.Y + 25, W: 46, H: 8}, preview.rowSelected, 3)
				p.Fill(ui.Rect{X: r.X + 11, Y: r.Y + 37, W: 36, H: 5}, preview.muted.Alpha(0.35), 2)
				// Upper right Bento workspace card
				rx := r.X + 67
				rw := r.W - 73
				p.Fill(ui.Rect{X: rx, Y: r.Y + 18, W: rw, H: r.H - 49}, preview.card, 6)
				p.Fill(ui.Rect{X: rx + 7, Y: r.Y + 24, W: 28, H: 7}, preview.accentSoft, 3)
				p.Fill(ui.Rect{X: rx + 7, Y: r.Y + 36, W: rw - 24, H: 5}, preview.muted.Alpha(0.35), 2)
				// Lower right companion CLI drawer card
				p.Fill(ui.Rect{X: rx, Y: r.Y + r.H - 27, W: rw, H: 21}, preview.elevated, 6)
				p.Fill(ui.Rect{X: rx + 7, Y: r.Y + r.H - 19, W: 14, H: 4}, preview.accent, 2)
				p.Fill(ui.Rect{X: rx + 25, Y: r.Y + r.H - 19, W: 48, H: 4}, preview.success.Alpha(0.75), 2)
			case styleTerminal:
				// Sharp topbar + micro sparkline
				p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: 14}, preview.topbar, 0)
				p.Line(r.X, r.Y+14, r.X+r.W, r.Y+14, 1, preview.divider)
				spark := (&ui.Path{}).MoveTo(r.X+r.W-40, r.Y+10).LineTo(r.X+r.W-30, r.Y+6).
					LineTo(r.X+r.W-20, r.Y+9).LineTo(r.X+r.W-10, r.Y+4)
				p.StrokePath(spark, 1.4, preview.accent)
				// Left grid pane [01]
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 14, W: 64, H: r.H - 25}, preview.sidebar, 0)
				p.Fill(ui.Rect{X: r.X, Y: r.Y + 14, W: 64, H: 9}, preview.elevated, 0)
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 28, W: 14, H: 6}, preview.accentSoft, 1)
				p.Fill(ui.Rect{X: r.X + 21, Y: r.Y + 28, W: 36, H: 6}, preview.rowSelected, 1)
				p.Fill(ui.Rect{X: r.X + 4, Y: r.Y + 38, W: 14, H: 6}, preview.secondaryAccent.Alpha(0.25), 1)
				p.Fill(ui.Rect{X: r.X + 21, Y: r.Y + 38, W: 30, H: 6}, preview.muted.Alpha(0.28), 1)
				p.Line(r.X+64, r.Y+14, r.X+64, r.Y+r.H-11, 1, preview.divider)
				// Right grid pane [02]
				p.Fill(ui.Rect{X: r.X + 64, Y: r.Y + 14, W: r.W - 64, H: r.H - 25}, preview.card, 0)
				p.Fill(ui.Rect{X: r.X + 64, Y: r.Y + 14, W: r.W - 64, H: 9}, preview.elevated, 0)
				p.Fill(ui.Rect{X: r.X + 70, Y: r.Y + 28, W: 28, H: 6}, preview.accent, 1)
				p.Fill(ui.Rect{X: r.X + 70, Y: r.Y + 40, W: 92, H: 4}, preview.muted.Alpha(0.35), 1)
				p.Fill(ui.Rect{X: r.X + 70, Y: r.Y + 49, W: 72, H: 4}, preview.accent.Alpha(0.5), 1)
				// Bottom keybind strip
				p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 11, W: r.W, H: 11}, preview.topbar, 0)
				p.Line(r.X, r.Y+r.H-11, r.X+r.W, r.Y+r.H-11, 1, preview.divider)
			}
		})
		box.Children(func() {
			if selected {
				ui.Box(c).Absolute().Top(6).Right(6).Size(18, 18).Radius(9).Center().
					Background(pal.accent).Children(func() {
					ui.Box(c).Size(10, 10).Draw(func(p *ui.Painter, r ui.Rect) {
						ck := (&ui.Path{}).MoveTo(r.X+1, r.Y+5.2).LineTo(r.X+4, r.Y+8).LineTo(r.X+9, r.Y+2)
						p.StrokePath(ck, 1.6, pal.onAccent)
					})
				})
			}
		})
		ui.Column(c).Gap(2).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Size(8, 8).Radius(4).Background(preview.accent)
				title := ui.Text(c, name).FontSize(12.5).FontWeight(650).TextColor(pal.text).SingleLine()
				if pal.monoTitles {
					title.Font("monospace")
				}
			})
			ui.Text(c, desc).FontSize(11).TextColor(pal.muted).LineHeight(1.35)
		})
	})
	if card.Clicked() {
		a.prefs.Style = string(spec.id)
		a.savePrefs()
	}
}

func (a *App) viewShortcutPreferences(c *ui.Context, pal *palette) {
	shortcuts := []struct{ label, keys string }{
		{"Command palette", shortcutKey(false, "K")},
		{"Settings", shortcutKey(false, ",")},
		{"New connection", shortcutKey(false, "N")},
		{"Rescan keys", shortcutKey(false, "R")},
		{"Focus key filter", shortcutKey(false, "F")},
		{"Save value", shortcutKey(false, "S")},
		{"Toggle sidebar", shortcutKey(false, "B")},
		{"Close tab", shortcutKey(true, "W")},
		{"Next / previous tab", "Ctrl+Tab / Ctrl+Shift+Tab"},
		{"Connect selected", shortcutKey(false, "Enter")},
	}
	a.prefGroup(c, pal, "Keyboard", func() {
		for _, s := range shortcuts {
			a.prefRow(c, pal, s.label, "", func() {
				ui.Text(c, s.keys).FontSize(11).TextColor(pal.muted).FontFeatures("tnum")
			})
		}
	})
	ui.Text(c, a.tr("Shortcuts are fixed for now; the command palette lists every action.")).
		FontSize(10.5).TextColor(pal.faint).Padding(0, 4)
}

func (a *App) viewDecoderPreferences(c *ui.Context, pal *palette) {
	a.prefGroup(c, pal, "Custom decoders", func() {
		if len(a.prefs.CustomDecoders) == 0 && !a.decoderEdit {
			ui.Text(c, a.tr("No custom decoders.")).FontSize(11).TextColor(pal.faint).Padding(8, 0)
		} else {
			for i, d := range a.prefs.CustomDecoders {
				ui.Row(c).Height(38).Padding(4, 6).Gap(6).Radius(6).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Grow(1).MinWidth(0).Gap(0).Children(func() {
						ui.Text(c, d.Name).FontSize(11).FontWeight(600).TextColor(pal.text).SingleLine()
						ui.Text(c, d.Command).Font("monospace").FontSize(9).TextColor(pal.faint).
							SingleLine().Ellipsis("…").Tooltip(d.Command)
					})
					iconButton(c, "decoder-edit-"+d.Name, iconPencil, a.tr("Edit decoder"), pal, func() {
						a.openDecoderEditor(i)
					})
					iconButton(c, "decoder-delete-"+d.Name, iconTrash, a.tr("Delete decoder"), pal, func() {
						a.deleteDecoder(i)
					})
				})
			}
		}
		if !a.decoderEdit {
			ui.Row(c).Padding(6, 0, 8, 0).Children(func() {
				if textButton(c, "decoder-add", a.tr("Add decoder"), false, false, pal).Clicked() {
					a.openDecoderEditor(-1)
				}
			})
		}
	})
	if a.decoderEdit {
		a.prefGroup(c, pal, "Custom decoder", func() {
			ui.Column(c).Gap(8).Padding(8, 0).Children(func() {
				ui.Field(c, a.tr("Name"), func() {
					ui.TextInput(c, &a.decoderName).Width(280)
				})
				ui.Field(c, a.tr("Decode command"), func() {
					ui.TextInput(c, &a.decoderCmd).Placeholder("decoder --option").Width(390)
				})
				ui.Field(c, a.tr("Encode command (optional)"), func() {
					ui.TextInput(c, &a.decoderEncode).Placeholder("encoder --option").Width(390)
				})
				ui.Text(c, a.tr("Reads the value on stdin. Only run programs you trust.")).
					FontSize(9.5).TextColor(pal.faint).LineHeight(1.3)
				if a.decoderErr != "" {
					ui.Text(c, a.tr(a.decoderErr)).FontSize(10.5).TextColor(pal.danger)
				}
				ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
					if textButton(c, "decoder-cancel", a.tr("Cancel"), false, false, pal).Clicked() {
						a.decoderEdit = false
					}
					if textButton(c, "decoder-save", a.tr("Save"), true, false, pal).
						Disabled(strings.TrimSpace(a.decoderName) == "" || strings.TrimSpace(a.decoderCmd) == "").Clicked() {
						a.saveDecoder()
					}
				})
			})
		})
	} else {
		ui.Text(c, a.tr("Named decoders appear as Custom: <name> in the value toolbar.")).
			FontSize(10).TextColor(pal.faint).Padding(0, 4)
	}
}

func (a *App) openDecoderEditor(index int) {
	a.decoderEdit = true
	a.decoderIndex = index
	a.decoderErr = ""
	if index >= 0 && index < len(a.prefs.CustomDecoders) {
		d := a.prefs.CustomDecoders[index]
		a.decoderName, a.decoderCmd, a.decoderEncode = d.Name, d.Command, d.EncodeCommand
	} else {
		a.decoderName, a.decoderCmd, a.decoderEncode = "", "", ""
	}
}

func (a *App) saveDecoder() {
	name, command := strings.TrimSpace(a.decoderName), strings.TrimSpace(a.decoderCmd)
	if name == "" || command == "" {
		a.decoderErr = "Name and command are required"
		return
	}
	for i, d := range a.prefs.CustomDecoders {
		if i != a.decoderIndex && d.Name == name {
			a.decoderErr = "A decoder with that name already exists"
			return
		}
	}
	oldName := ""
	if a.decoderIndex >= 0 && a.decoderIndex < len(a.prefs.CustomDecoders) {
		oldName = a.prefs.CustomDecoders[a.decoderIndex].Name
		a.prefs.CustomDecoders[a.decoderIndex] = CustomDecoder{Name: name, Command: command, EncodeCommand: strings.TrimSpace(a.decoderEncode)}
	} else {
		a.prefs.CustomDecoders = append(a.prefs.CustomDecoders, CustomDecoder{Name: name, Command: command, EncodeCommand: strings.TrimSpace(a.decoderEncode)})
	}
	if oldName != "" && a.prefs.DefaultDecode == "Custom: "+oldName {
		a.prefs.DefaultDecode = "Custom: " + name
	}
	for _, s := range a.sessions {
		if oldName != "" && s.valDecode == "Custom: "+oldName {
			s.valDecode = "Custom: " + name
		}
		if s.valDecode == "Custom: "+name {
			if (s.val.Type == "string" || s.val.Type == "json") && !s.editorModified() {
				s.prepareDecodedEditor(s.rawString())
			}
		}
	}
	a.decoderEdit = false
	a.savePrefs()
}

func (a *App) deleteDecoder(index int) {
	if index < 0 || index >= len(a.prefs.CustomDecoders) {
		return
	}
	name := a.prefs.CustomDecoders[index].Name
	a.prefs.CustomDecoders = append(a.prefs.CustomDecoders[:index], a.prefs.CustomDecoders[index+1:]...)
	if a.prefs.DefaultDecode == "Custom: "+name {
		a.prefs.DefaultDecode = "None"
	}
	for _, s := range a.sessions {
		if s.valDecode == "Custom: "+name {
			s.valDecode = "None"
			if s.decodedCancel != nil {
				s.decodedCancel()
				s.decodedCancel = nil
			}
			s.editCodec = valueCodec{}
			if (s.val.Type == "string" || s.val.Type == "json") && !s.editorModified() {
				s.prepareDecodedEditor(s.rawString())
			}
		}
	}
	if a.decoderEdit {
		a.decoderEdit = false
	}
	a.savePrefs()
}

type paletteCommand struct {
	id, title, detail, shortcut string
	run                         func()
}

func (a *App) paletteCommands() []paletteCommand {
	cmds := []paletteCommand{
		{"new", a.tr("New connection"), a.tr("Open the connection editor"), shortcutKey(false, "N"), func() {
			a.stopOtherLive(-1)
			a.active = -1
			a.newConnection()
		}},
		{"prefs", a.tr("Preferences"), a.tr("Appearance, defaults and updates"), shortcutKey(false, ","), a.openPreferences},
		{"update", a.tr("Check for updates"), a.tr("Look for a newer GitHub release"), "", a.checkUpdates},
		{"theme-system", a.tr("Use system theme"), "", "", func() { a.prefs.Theme = "System"; a.savePrefs() }},
		{"theme-light", a.tr("Use light theme"), "", "", func() { a.prefs.Theme = "Light"; a.savePrefs() }},
		{"theme-dark", a.tr("Use dark theme"), "", "", func() { a.prefs.Theme = "Dark"; a.savePrefs() }},
	}
	for _, spec := range themeStyles {
		id := string(spec.id)
		cmds = append(cmds, paletteCommand{
			"style-" + id,
			a.tr("Theme: %s", a.tr(spec.name)),
			a.tr(spec.description),
			"",
			func() { a.prefs.Style = id; a.savePrefs() },
		})
	}
	if s := a.cur(); s != nil {
		cmds = append(cmds,
			paletteCommand{"rescan", a.tr("Rescan keys"), a.tr("Run SCAN again"), shortcutKey(false, "R"), s.rescan},
			paletteCommand{"filter", a.tr("Focus key filter"), "", shortcutKey(false, "F"), func() { a.prefs.SidebarHidden = false; s.valueFull = false; s.focusSearch = true }},
			paletteCommand{"export", a.tr("Export keys as CSV"), "", "", func() { a.exportSessionCSV(s) }},
			paletteCommand{"close", a.tr("Close connection"), "", shortcutKey(true, "W"), func() { a.closeSession(a.active) }},
		)
		tools := []struct {
			id, title string
		}{
			{"browser", "Browser"}, {"status", "Status"}, {"cli", "CLI"},
			{"slowlog", "Slow log"}, {"monitor", "Monitor"},
			{"pubsub", "Pub/Sub"}, {"cmdlog", "Cmd log"},
		}
		for i, t := range tools {
			id := t.id
			cmds = append(cmds, paletteCommand{
				"tool-" + id, a.tr("Show " + t.title), "", shortcutKey(false, fmt.Sprint(i+1)), func() { s.setTool(id) },
			})
		}
	}
	cmds = append(cmds, paletteCommand{"sidebar", a.tr("Toggle sidebar"), "", shortcutKey(false, "B"), a.toggleSidebar})
	if s := a.cur(); s != nil {
		if !s.cfg.ReadOnly {
			cmds = append(cmds, paletteCommand{"import", a.tr("Import keys from CSV"), "", "", func() { a.importSessionCSV(s) }})
			cmds = append(cmds, paletteCommand{"new-key", a.tr("New key"), "", "", func() { a.openNewKey(s) }})
		}
		if s.valKey != "" {
			cmds = append(cmds, paletteCommand{"reload-value", a.tr("Reload value"), "", "", s.reloadValue})
			if s.canSaveValue() && s.editorModified() {
				cmds = append(cmds, paletteCommand{"save-value", a.tr("Save value"), "", shortcutKey(false, "S"), func() { s.saveString() }})
			}
		}
	}
	return append(cmds, a.navigationCommands()...)
}

func (a *App) filteredPalette() []paletteCommand {
	q := strings.ToLower(strings.TrimSpace(a.paletteQuery))
	var out []paletteCommand
	for _, cmd := range a.paletteCommands() {
		if q == "" || strings.Contains(strings.ToLower(cmd.title+" "+cmd.detail), q) {
			out = append(out, cmd)
			if len(out) == 40 {
				break
			}
		}
	}
	return out
}

func (a *App) viewPalette(c *ui.Context) {
	if !a.paletteOpen {
		return
	}
	pal := a.paletteFor(c)
	modal := ui.Modal(c.Key("palette-modal"), &a.paletteOpen, func() {
		ui.Column(c).Width(520).Padding(4).Gap(8).Children(func() {
			c.OnShortcut(0, ui.KeyDown, func() {
				a.paletteIndex = min(a.paletteIndex+1, len(a.filteredPalette())-1)
				a.paletteReveal = true
			})
			c.OnShortcut(0, ui.KeyUp, func() {
				a.paletteIndex = max(0, a.paletteIndex-1)
				a.paletteReveal = true
			})
			ui.Text(c, a.tr("Command palette")).FontSize(15).FontWeight(650).TextColor(pal.text)
			input := a.searchField(c, pal, &a.paletteQuery, "Search commands, connections or recent keys").AutoFocus()
			cmds := a.filteredPalette()
			if input.Changed() {
				a.paletteIndex, a.paletteReveal = 0, true
			}
			a.paletteIndex = max(0, min(a.paletteIndex, len(cmds)-1))
			if len(cmds) == 0 {
				ui.Text(c, a.tr("No matching commands")).FontSize(11.5).TextColor(pal.faint).Padding(8, 4)
			} else {
				ui.Scroll(c).MaxHeight(340).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						for i, cmd := range cmds {
							row := ui.Row(c.Key("cmd-"+cmd.id)).Height(34).Padding(0, 8).Gap(8).
								Radius(pal.controlRadius).AlignItems(ui.Center).FocusRing(false)
							if i == a.paletteIndex {
								selectedRow(row, pal)
								if a.paletteReveal {
									row.ScrollIntoView()
								}
							} else if row.Hovered() {
								row.Background(pal.rowHover)
							}
							row.Children(func() {
								ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
									ui.Text(c, cmd.title).FontSize(12).FontWeight(550).TextColor(pal.text).SingleLine()
									if cmd.detail != "" {
										ui.Text(c, cmd.detail).FontSize(11).TextColor(pal.faint).SingleLine().Ellipsis("…")
									}
								})
								if cmd.shortcut != "" {
									ui.Text(c, cmd.shortcut).FontSize(10).TextColor(pal.faint)
								}
							})
							row.OnClick(func() {
								a.paletteOpen = false
								cmd.run()
							})
						}
					})
				})
			}
			a.paletteReveal = false
			ui.Text(c, a.tr("↑ ↓ to choose · Enter to open · Esc to close")).FontSize(11).TextColor(pal.muted)
			if input.Submitted() && len(cmds) > 0 {
				a.paletteOpen = false
				cmds[a.paletteIndex].run()
			}
		})
	})
	if modal.OverlayShortcut(ui.Cmd, ui.KeyK) || modal.OverlayShortcut(ui.Cmd|ui.Shift, ui.KeyP) {
		a.paletteOpen = false
	}
	if modal.OverlayShortcut(ui.Cmd, ui.KeyComma) {
		a.openPreferences()
	}
}

// handleShortcuts runs the global keyboard shortcuts. It is called before
// the frame is built, so a shortcut can change what the frame shows.
func (a *App) handleShortcuts(c *ui.Context) {
	if a.editGuard != nil || a.confirmOpen || a.rowConfirmOpen || a.slowResetOpen ||
		a.renameOpen || a.ttlOpen || a.newKeyOpen || a.rowOpen || a.csvImportOpen ||
		a.csvExportOpen || a.groupDestroyOpen || a.connDeleteOpen || a.groupRenameOpen {
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyK) || c.Shortcut(ui.Cmd|ui.Shift, ui.KeyP) {
		a.togglePalette()
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyComma) {
		a.openPreferences()
		return
	}
	if a.paletteOpen {
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyB) {
		a.toggleSidebar()
		return
	}
	if s := a.cur(); s != nil && normalizeStyle(a.prefs.Style) == styleBento && c.Shortcut(ui.Cmd, ui.KeyJ) {
		s.bentoDrawerOpen = !s.bentoDrawerOpen
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyN) {
		a.stopOtherLive(-1)
		a.active = -1
		a.newConnection()
		return
	}
	if a.cur() == nil {
		if c.Shortcut(ui.Cmd, ui.KeyUp) {
			a.selectConnOffset(-1)
			return
		}
		if c.Shortcut(ui.Cmd, ui.KeyDown) {
			a.selectConnOffset(1)
			return
		}
		if c.Shortcut(ui.Cmd, ui.KeyEnter) {
			a.connectSelected()
			return
		}
	}
	if len(a.sessions) > 0 {
		if c.Shortcut(ui.Ctrl|ui.Shift, ui.KeyTab) {
			a.cycleSession(-1)
			return
		}
		if c.Shortcut(ui.Ctrl, ui.KeyTab) {
			a.cycleSession(1)
			return
		}
	}
	s := a.cur()
	if s == nil {
		return
	}
	if s.valueFull && c.Shortcut(0, ui.KeyEscape) {
		s.valueFull = false
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyR) {
		s.rescan()
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) {
		a.prefs.SidebarHidden = false
		s.valueFull = false
		s.focusSearch = true
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) {
		if s.canSaveValue() && s.editorModified() {
			s.saveString()
		}
		return
	}
	if c.Shortcut(ui.Cmd|ui.Shift, ui.KeyW) {
		a.closeSession(a.active)
		return
	}
	toolKeys := []struct {
		key ui.Key
		id  string
	}{
		{ui.Key1, "browser"}, {ui.Key2, "status"}, {ui.Key3, "cli"}, {ui.Key4, "slowlog"},
		{ui.Key5, "monitor"}, {ui.Key6, "pubsub"}, {ui.Key7, "cmdlog"},
	}
	for _, t := range toolKeys {
		if c.Shortcut(ui.Cmd, t.key) {
			s.setTool(t.id)
			return
		}
	}
}

// shortcutKey labels a shortcut for the platform.
func shortcutKey(shift bool, key string) string {
	if runtime.GOOS == "darwin" {
		if shift {
			return "⇧⌘" + key
		}
		return "⌘" + key
	}
	if shift {
		return "Ctrl+Shift+" + key
	}
	return "Ctrl+" + key
}

func (a *App) viewBehaviorPreferences(c *ui.Context, pal *palette) {
	a.prefGroup(c, pal, "Browsing", func() {
		for _, f := range []struct {
			label string
			value *float64
			max   float64
		}{
			{"Scan size", &a.prefs.ScanSize, 100000},
			{"Value page size", &a.prefs.ValuePageSize, 10000},
			{"Refresh interval (seconds)", &a.prefs.RefreshSeconds, 3600},
		} {
			a.prefRow(c, pal, f.label, "", func() {
				if ui.NumberInput(c.Key(f.label), f.value, 1, f.max, 1).Changed() {
					a.savePrefs()
				}
			})
		}
	})
	a.prefGroup(c, pal, "Editor & CLI", func() {
		for _, f := range []struct {
			label string
			font  *string
			size  *float64
		}{
			{"Editor font", &a.prefs.EditorFont, &a.prefs.EditorSize},
			{"CLI font", &a.prefs.CLIFont, &a.prefs.CLISize},
		} {
			a.prefRow(c, pal, f.label, "", func() {
				ui.Row(c.Key(f.label)).Gap(6).Children(func() {
					if ui.TextInput(c, f.font).Width(105).Changed() {
						a.savePrefs()
					}
					if ui.NumberInput(c, f.size, 8, 40, 1).Changed() {
						a.savePrefs()
					}
				})
			})
		}
		for _, f := range []struct {
			label string
			on    *bool
		}{
			{"Line numbers", a.prefs.LineNumbers}, {"Code folding", a.prefs.Folding}, {"Soft wrap", &a.prefs.SoftWrap},
		} {
			a.prefSwitch(c, pal, f.label, f.on, a.savePrefs)
		}
	})
}

func (a *App) configureEditor(state *editor.State) {
	state.Font = ui.Font{Family: a.prefs.EditorFont, Size: float32(a.prefs.EditorSize)}
	state.SoftWrap = a.prefs.SoftWrap
	state.LineNumbers = editor.LineNumbersOn
	if a.prefs.LineNumbers != nil && !*a.prefs.LineNumbers {
		state.LineNumbers = editor.LineNumbersOff
	}
	state.NoFolding = a.prefs.Folding != nil && !*a.prefs.Folding
}
