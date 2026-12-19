package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestPreferencesPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preferences.json")
	p, err := loadPreferences(path)
	if err != nil || p.Theme != "System" || p.Style != string(styleObsidian) || p.Language != "system" || p.DefaultFormat != "Raw" ||
		p.Startup != "Connection list" {
		t.Fatalf("defaults %+v %v", p, err)
	}
	p.Theme, p.Style, p.Language, p.DefaultFormat, p.DefaultDecode, p.CheckUpdates = "Dark", string(styleAtelier), "简体中文", "JSON", "Base64", true
	p.Startup, p.LastProfile, p.LastDB = "Last session", "p1", 3
	p.CustomDecoders = []CustomDecoder{{Name: "Cat", Command: "cat"}}
	if err := savePreferences(path, p); err != nil {
		t.Fatal(err)
	}
	got, err := loadPreferences(path)
	if err != nil || got.Theme != "Dark" || got.Style != string(styleAtelier) || got.Language != "zh-Hans" || got.DefaultFormat != "JSON" ||
		!got.CheckUpdates || got.Startup != "Last session" || got.LastProfile != "p1" || got.LastDB != 3 ||
		len(got.CustomDecoders) != 1 || got.CustomDecoders[0].Name != "Cat" {
		t.Fatalf("loaded %+v %v", got, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v %v", info.Mode(), err)
	}
}

func TestStylePreferenceMigrationAndSelection(t *testing.T) {
	for _, tc := range []struct {
		json string
		want string
	}{
		{`{"background":"Petal","vibrancy":true,"backgroundTransparency":40}`, string(styleObsidian)},
		{`{"style":"Atelier"}`, string(styleAtelier)},
		{`{"style":"Bento"}`, string(styleBento)},
		{`{"style":"Terminal"}`, string(styleTerminal)},
		{`{"style":"unknown-theme"}`, string(styleObsidian)},
	} {
		t.Run(tc.json, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "preferences.json")
			if err := os.WriteFile(path, []byte(tc.json), 0o600); err != nil {
				t.Fatal(err)
			}
			p, err := loadPreferences(path)
			if err != nil || p.Style != tc.want {
				t.Fatalf("loaded style %q, want %q: %v", p.Style, tc.want, err)
			}
			if err := savePreferences(path, p); err != nil {
				t.Fatal(err)
			}
			p, err = loadPreferences(path)
			if err != nil || p.Style != tc.want {
				t.Fatalf("saved style %q, want %q: %v", p.Style, tc.want, err)
			}
		})
	}
}

func TestAllFourThemesRenderAndSwitch(t *testing.T) {
	h := newUIFlow(t)
	h.a.prefsOpen, h.a.prefsTab = true, settingsAppearance
	st := ui.NewTester(h.a.settingsView, 820, 620)
	for _, spec := range themeStyles {
		if err := st.Click(spec.name); err != nil {
			t.Fatalf("click %s: %v", spec.name, err)
		}
		st.Frame()
		if h.a.prefs.Style != string(spec.id) {
			t.Fatalf("style=%q, want %q", h.a.prefs.Style, spec.id)
		}
		saved, err := loadPreferences(h.a.prefsPath)
		if err != nil || saved.Style != string(spec.id) {
			t.Fatalf("saved style=%q, want %q: %v", saved.Style, spec.id, err)
		}
	}

	// Render main window + settings across all 4 styles in both light and dark modes,
	// exercising Atelier's right metadata drawer, Bento's companion CLI drawer,
	// Obsidian's activity rail, and Terminal's numbered grid panes.
	a := newApp()
	s := testSession(a, ConnConfig{
		Addr:              "10.42.0.18:6379",
		ConnectionOptions: ConnectionOptions{Environment: "Production"},
	})
	s.info = "Redis 8.12.2"
	for _, k := range []string{"user:session:9041", "user:profile:9041", "order:cart:2026", "rate:limit:api", "stream:events:pay"} {
		s.keys.add(k)
	}
	s.sel.Add("user:session:9041")
	s.valKey = "user:session:9041"
	s.val = Value{
		Type: "string",
		Str:  "{\n  \"uid\": 9041,\n  \"handle\": \"kai.cui\",\n  \"role\": \"platform_admin\",\n  \"mfa_verified\": true,\n  \"region\": \"ap-northeast-1\"\n}",
		TTL:  42 * time.Minute,
		Size: 138,
	}
	s.strEditor.Buffer = editor.NewBuffer(s.val.Str)
	s.strEditor.Buffer.SetLanguage(sniffLanguage(s.val.Str))
	s.strEditor.Buffer.MarkSaved()
	s.cliEntries = []cliEntry{
		{command: "TTL user:session:9041", result: "(integer) 2520"},
		{command: "PING", result: "PONG"},
	}
	s.statusHistory = []statusSample{
		{clients: 12, input: 8, output: 14},
		{clients: 18, input: 16, output: 22},
		{clients: 15, input: 12, output: 19},
		{clients: 24, input: 28, output: 36},
		{clients: 21, input: 20, output: 30},
	}
	s.bentoDrawerOpen = true
	tt := ui.NewTester(a.view, 1180, 760)
	for _, spec := range themeStyles {
		a.prefs.Style = string(spec.id)
		for _, dark := range []bool{true, false} {
			mode := "light"
			if dark {
				mode = "dark"
			}
			tt.SetDark(dark)
			tt.Frame()
			img := tt.Image()
			if got := img.RGBAAt(2, 300).A; got != 255 {
				t.Fatalf("style=%s dark=%t: canvas alpha=%d, want 255", spec.id, dark, got)
			}
			for _, tool := range []string{"Browser", "Status", "CLI", "Slow log", "Monitor", "Pub/Sub", "Cmd log"} {
				if !tt.HasText(tool) {
					t.Fatalf("style=%s dark=%t missing tool %q", spec.id, dark, tool)
				}
			}
			saveParityView(t, tt, "theme-"+string(spec.id)+"-"+mode)
		}
		switch spec.id {
		case styleAtelier:
			if !tt.HasText("KEY METADATA") {
				t.Fatalf("atelier missing right metadata inspector: %v", tt.Texts())
			}
		case styleBento:
			if !tt.HasText("Console") || !tt.HasText("Command input") {
				t.Fatalf("bento missing companion console drawer: %v", tt.Texts())
			}
		case styleTerminal:
			if !tt.HasText("01 //") || !tt.HasText("02 //") {
				t.Fatalf("terminal missing grid pane tags: %v", tt.Texts())
			}
		}
	}
	a.prefs.Style = string(styleObsidian)
	a.prefsOpen, a.prefsTab = true, settingsAppearance
	settingsTT := ui.NewTester(a.settingsView, 820, 620)
	settingsTT.SetDark(true)
	settingsTT.Frame()
	saveParityView(t, settingsTT, "settings-appearance-dark")
	settingsTT.SetDark(false)
	settingsTT.Frame()
	saveParityView(t, settingsTT, "settings-appearance-light")
}

func TestPreferenceSwitchesPersist(t *testing.T) {
	for _, tc := range []struct {
		label string
		tab   int
		value func(*Preferences) *bool
	}{
		{"Check for updates on launch", settingsGeneral, func(p *Preferences) *bool { return &p.CheckUpdates }},
		{"Line numbers", settingsGeneral, func(p *Preferences) *bool { return p.LineNumbers }},
		{"Code folding", settingsGeneral, func(p *Preferences) *bool { return p.Folding }},
		{"Soft wrap", settingsGeneral, func(p *Preferences) *bool { return &p.SoftWrap }},
	} {
		t.Run(tc.label, func(t *testing.T) {
			a := newApp()
			a.prefsPath = filepath.Join(t.TempDir(), "preferences.json")
			a.prefsOpen, a.prefsTab = true, tc.tab
			tt := ui.NewTester(a.settingsView, 820, 1000)
			initial := *tc.value(&a.prefs)
			check := func(want bool) {
				t.Helper()
				for range 3 {
					tt.Frame()
				}
				saved, err := loadPreferences(a.prefsPath)
				if err != nil || *tc.value(&a.prefs) != want || *tc.value(&saved) != want {
					t.Fatalf("switch did not retain and save %t: %v", want, err)
				}
			}
			r, ok := tt.Find(tc.label)
			if !ok || r.H == 0 {
				t.Fatal("missing preference switch")
			}
			tt.ClickAt(r.X+8, r.Y+r.H/2) // the label
			check(!initial)
			tt.Key(0, ui.KeySpace)
			check(initial)
			tt.ClickAt(r.X+r.W-19, r.Y+r.H/2) // the switch track
			check(!initial)
			a.prefsTab = settingsShortcuts
			tt.Frame()
			a.prefsTab = tc.tab
			check(!initial)
		})
	}
}

func TestPreferencesDefaultsForNewSessions(t *testing.T) {
	a := newApp()
	a.prefs.DefaultFormat = "JSON"
	a.prefs.DefaultDecode = "Base64"
	s := testSession(a, ConnConfig{Addr: "127.0.0.1:6379"})
	if s.valFormat != "JSON" || s.valDecode != "Base64" {
		t.Fatalf("format %q decode %q", s.valFormat, s.valDecode)
	}
}

func TestTranslations(t *testing.T) {
	a := newApp()
	a.prefs.Language = "en"
	if got := a.tr("Browser"); got != "Browser" {
		t.Fatalf("follow system should be English here: %q", got)
	}
	a.prefs.Language = "zh-Hans"
	if got := a.tr("Browser"); got != "浏览" {
		t.Fatalf("follow system Chinese -> %q", got)
	}
	a.prefs.Language = "en"
	a.prefs.Language = "简体中文"
	if got := a.tr("Browser"); got != "浏览" {
		t.Fatalf("Browser -> %q", got)
	}
	if got := a.tr("Command palette"); got != "命令面板" {
		t.Fatalf("palette -> %q", got)
	}
	if got := a.tr("not in the dictionary"); got != "not in the dictionary" {
		t.Fatalf("fallback %q", got)
	}
	testSession(a, ConnConfig{Addr: "127.0.0.1:6379"})
	tt := ui.NewTester(a.view, 1180, 760)
	for _, want := range []string{"浏览", "状态", "命令行", "慢日志", "监视器", "发布/订阅", "命令日志"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in %q", want, tt.Texts())
		}
	}
}

func TestShortcutsOpenPaletteAndPreferences(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if !a.paletteOpen {
		t.Fatal("Cmd+K did not open the palette")
	}
	if !tt.HasText("Command palette") {
		t.Fatalf("palette texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	if a.paletteOpen {
		t.Fatal("Cmd+K did not close the palette")
	}
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyComma)
	tt.Frame()
	if !a.prefsOpen || a.paletteOpen {
		t.Fatalf("prefs %v palette %v", a.prefsOpen, a.paletteOpen)
	}
	st := ui.NewTester(a.settingsView, 820, 620)
	for _, want := range []string{"General", "Default format", "Version", appVersion} {
		if !st.HasText(want) {
			t.Fatalf("missing %q in %q", want, st.Texts())
		}
	}
	if err := st.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	for _, want := range []string{"Appearance", "Language", "Theme style", "Obsidian Bench", "Atelier Paper", "Bento Command", "Terminal Grid", "Follow System", "Light", "Dark"} {
		if !st.HasText(want) {
			t.Fatalf("appearance missing %q in %q", want, st.Texts())
		}
	}
}

func TestShortcutToolPages(t *testing.T) {
	a := newApp()
	s := testSession(a, ConnConfig{Addr: "127.0.0.1:6379"})
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Key(ui.Cmd, ui.Key2)
	tt.Frame()
	if s.tool != "status" {
		t.Fatalf("tool %q", s.tool)
	}
	tt.Key(ui.Cmd, ui.Key7)
	tt.Frame()
	if s.tool != "cmdlog" {
		t.Fatalf("tool %q", s.tool)
	}
}

func TestPaletteFilters(t *testing.T) {
	a := newApp()
	a.paletteOpen = true
	a.paletteQuery = "preferences"
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("Preferences") || tt.HasText("Use light theme") {
		t.Fatalf("palette filter %q", tt.Texts())
	}
}

func TestLanguageNormalization(t *testing.T) {
	p := Preferences{Language: "中文"}
	p.normalize()
	if p.Language != "zh-Hans" {
		t.Fatalf("legacy language %q", p.Language)
	}
	p = Preferences{}
	p.normalize()
	if p.Language != "system" {
		t.Fatalf("default language %q", p.Language)
	}
}

func TestRememberActiveSession(t *testing.T) {
	a := newApp()
	a.prefsPath = filepath.Join(t.TempDir(), "preferences.json")
	s := testSession(a, ConnConfig{Addr: "127.0.0.1:6379"})
	s.db = 3
	a.rememberActiveSession()
	got, err := loadPreferences(a.prefsPath)
	if err != nil || got.LastProfile != "test" || got.LastDB != 3 {
		t.Fatalf("last session %+v %v", got, err)
	}
}

func TestStartupPreferenceUI(t *testing.T) {
	a := newApp()
	a.prefsOpen = true
	st := ui.NewTester(a.settingsView, 820, 620)
	if !st.HasText("Open on launch") || !st.HasText("Connection list") {
		t.Fatalf("startup setting: %q", st.Texts())
	}
	if err := st.Click("Connection list"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	if err := st.Click("Last session"); err != nil {
		t.Fatal(err)
	}
	st.Frame()
	if a.prefs.Startup != "Last session" {
		t.Fatalf("startup %q", a.prefs.Startup)
	}
}
