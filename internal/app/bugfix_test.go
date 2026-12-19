package app

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/alicebob/miniredis/v2"
	"github.com/andybalholm/brotli"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	pickletypes "github.com/nlpodyssey/gopickle/types"
	"github.com/redis/go-redis/v9"
	"github.com/vmihailenco/msgpack/v5"
)

func TestKeyTreeLeadingSeparatorAndEmptyKey(t *testing.T) {
	tree := newKeyTree(":")
	for _, k := range []string{"user:1", ":1:cache", ":2:data", "alpha"} {
		if !tree.add(k) {
			t.Fatalf("failed to add %q", k)
		}
	}
	roots := tree.rootPaths()
	for _, want := range []string{"", "alpha", "user"} {
		if !slices.Contains(roots, want) {
			t.Fatalf("rootPaths %v missing %q", roots, want)
		}
	}
	if kids := tree.childPaths(""); !reflect.DeepEqual(kids, []string{":1", ":2"}) {
		t.Fatalf("childPaths('') = %v", kids)
	}
	tree.remove(":1:cache")
	tree.remove(":2:data")
	roots = tree.rootPaths()
	if !reflect.DeepEqual(roots, []string{"alpha", "user"}) {
		t.Fatalf("after removing leading-separator keys, rootPaths = %v", roots)
	}
	// Empty key itself must not clobber root either.
	if !tree.add("") {
		t.Fatal("failed to add empty key")
	}
	if !slices.Contains(tree.rootPaths(), "user") {
		t.Fatalf("empty key hid other roots: %v", tree.rootPaths())
	}
	tree.remove("")
	if !reflect.DeepEqual(tree.rootPaths(), []string{"alpha", "user"}) {
		t.Fatalf("after removing empty key, rootPaths = %v", tree.rootPaths())
	}
}

func TestEscapeGlobPreservesBinaryBytes(t *testing.T) {
	in := "\xff:a*b?[c]\\"
	got := escapeGlob(in)
	want := "\xff:a\\*b\\?\\[c\\]\\\\"
	if got != want {
		t.Fatalf("escapeGlob(%x) = %x, want %x", in, got, want)
	}
}

func TestFormatFloatPrecisionAndZSetCSVRoundTrip(t *testing.T) {
	if got := formatFloat(1e-7); got != "1e-07" {
		t.Fatalf("formatFloat(1e-7) = %q", got)
	}
	if got := formatFloat(1.123456789); got != "1.123456789" {
		t.Fatalf("formatFloat(1.123456789) = %q", got)
	}
	st, _ := testStore(t)
	ctx := context.Background()
	if err := st.CreateKey(ctx, "scores", "zset", NewKeyValue{Scores: map[string]float64{"tiny": 1e-7, "precise": 1.123456789}}, 0); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "zset.csv")
	if n, skipped, err := exportSessionCSVWithTTL(ctx, st, path, []string{"scores"}, false); err != nil || n != 1 || skipped != 0 {
		t.Fatalf("export: %d %d %v", n, skipped, err)
	}
	if _, err := st.DeleteKeys(ctx, "scores"); err != nil {
		t.Fatal(err)
	}
	if n, skipped, err := importSessionCSVWithOptions(ctx, st, path, defaultCSVImportOptions()); err != nil || n != 1 || skipped != 0 {
		t.Fatalf("import: %d %d %v", n, skipped, err)
	}
	v, err := st.ExportValue(ctx, "scores")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, p := range v.Pairs {
		got[p[0]] = p[1]
	}
	if got["tiny"] != "1e-07" || got["precise"] != "1.123456789" {
		t.Fatalf("zset scores lost precision: %v", got)
	}
}

func TestCSVOverwriteSafetyNumbersAndTTLOverflow(t *testing.T) {
	st, _ := testStore(t)
	ctx := context.Background()
	if err := st.CreateKey(ctx, "keep", "string", NewKeyValue{String: "original"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		"key,type,ttl,value\nkeep,hash,0,{}\n",
		"key,type,ttl,value\nkeep,list,0,[]\n",
		"key,type,ttl,value\nkeep,set,0,[]\n",
		"key,type,ttl,value\nkeep,zset,0,[]\n",
		"key,type,ttl,value\nkeep,stream,0,[{\"id\":\"1-0\",\"fields\":{}}]\n",
		"key,type,ttl,value\nkeep,string,10000000000,overflow\n",
	} {
		path := filepath.Join(t.TempDir(), "bad.csv")
		if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		n, skipped, err := importSessionCSVWithOptions(ctx, st, path, CSVImportOptions{Conflict: "Overwrite", TTLMode: "Include"})
		if err == nil || n != 0 || skipped != 1 {
			t.Fatalf("expected bad row rejection for %q: n=%d skipped=%d err=%v", bad, n, skipped, err)
		}
		if v, _ := st.GetValue(ctx, "keep"); v.Str != "original" {
			t.Fatalf("existing key was clobbered by %q: %+v", bad, v)
		}
	}
	v, err := decodeCSVValue("hash", `{"id":9007199254740993,"empty":null}`)
	if err != nil {
		t.Fatal(err)
	}
	if v.Fields["id"] != "9007199254740993" || v.Fields["empty"] != "" {
		t.Fatalf("hash decode corrupted values: %+v", v.Fields)
	}
}

func TestContainsScanAndValueMatchEscapeGlob(t *testing.T) {
	if got := scanPattern("user:*[1]?"); got != `*user:\*\[1\]\?*` {
		t.Fatalf("scanPattern did not escape glob: %q", got)
	}
	s := &session{val: Value{Type: "hash"}, valQuery: "items[0]"}
	if got := s.valueMatch(); got != `*items\[0\]*` {
		t.Fatalf("hash valueMatch = %q", got)
	}
	s.val.Type = "list"
	if got := s.valueMatch(); got != "*items[0]*" {
		t.Fatalf("list valueMatch should stay literal: %q", got)
	}
}

func TestCodecTrailingBytesAndAutoDetection(t *testing.T) {
	var br bytes.Buffer
	bw := brotli.NewWriter(&br)
	_, _ = bw.Write([]byte("brotli"))
	_ = bw.Close()
	if got := detectDecode(br.String()); got != "Brotli" {
		t.Fatalf("brotli detected as %q, want Brotli", got)
	}

	var fl bytes.Buffer
	fw, _ := flate.NewWriter(&fl, flate.DefaultCompression)
	_, _ = fw.Write([]byte("deflated payload for auto detect"))
	_ = fw.Close()
	if got := detectDecode(fl.String()); got != "Deflate" {
		t.Fatalf("flate detected as %q, want Deflate", got)
	}

	for _, raw := range []string{
		string([]byte{0xff}),
		string([]byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10}),
	} {
		if got := detectDecode(raw); got != "None" {
			t.Fatalf("binary %x falsely detected as %q", raw, got)
		}
	}

	mp, err := msgpack.Marshal(map[string]any{"a": 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := detectDecode(string(mp)); got != "Msgpack" {
		t.Fatalf("msgpack detected as %q", got)
	}
	if err := checkSerialized(append(mp, 0x01), "Msgpack"); err == nil {
		t.Fatal("trailing bytes after msgpack accepted")
	}
	if err := checkSerialized([]byte(`s:1:"a";trailing`), "PHP"); err == nil {
		t.Fatal("trailing bytes after PHP accepted")
	}
}

func TestPHPDecoderLinearTimeDeepMixedArray(t *testing.T) {
	// Previously caused O(2^50) backtracking hang in phpserialize.
	payload := `N;`
	for i := 0; i < 50; i++ {
		payload = `a:2:{i:0;` + payload + `s:1:"a";i:0;}`
	}
	start := time.Now()
	got, err := decodeValue([]byte(payload), "PHP")
	if err != nil {
		t.Fatalf("decodePHP failed: %v", err)
	}
	if !json.Valid(got) {
		t.Fatalf("invalid JSON from decodePHP: %s", got)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("decodePHP was too slow: %v", time.Since(start))
	}
}

func TestXMLFormattingPreservesNamespacesAndAutoDetect(t *testing.T) {
	defaultNS := `<root xmlns="http://example.com"><a/></root>`
	formatted := formatXML([]byte(defaultNS))
	if strings.Count(formatted, `xmlns="http://example.com"`) != 1 {
		t.Fatalf("duplicate or missing xmlns: %s", formatted)
	}
	prefixedNS := `<ns:root xmlns:ns="http://example.com"><ns:item attr="1&amp;2">hi</ns:item></ns:root>`
	formatted = formatXML([]byte(prefixedNS))
	if strings.Contains(formatted, "_xmlns") || !strings.Contains(formatted, `<ns:root xmlns:ns="http://example.com">`) || !strings.Contains(formatted, `attr="1&amp;2"`) {
		t.Fatalf("corrupted prefixed XML: %s", formatted)
	}
	if _, err := (valueCodec{format: "XML"}).save(formatted); err != nil {
		t.Fatalf("formatted namespaced XML failed validation: %v\n%s", err, formatted)
	}

	if got := detectFormat([]byte("<3")); got != "Raw" {
		t.Fatalf("<3 detected as %q", got)
	}
	if got := detectFormat([]byte{0x3c, 0xff, 0xfe}); got != "Hex" {
		t.Fatalf("binary starting with '<' detected as %q", got)
	}
}

func TestYAMLSerializationAndEmptyString(t *testing.T) {
	if got, err := formatValue("", "YAML", "None"); err != nil || got != "" {
		t.Fatalf("empty YAML formatted as %q %v", got, err)
	}
	codec := valueCodec{format: "YAML", decode: "Msgpack"}
	encoded, err := codec.save("a: 1\nb: hello\n")
	if err != nil {
		t.Fatalf("YAML -> Msgpack save failed: %v", err)
	}
	decoded, err := decodeValue(encoded, "Msgpack")
	if err != nil || !strings.Contains(string(decoded), `"hello"`) {
		t.Fatalf("YAML -> Msgpack decode: %s %v", decoded, err)
	}
	jsonCodec := valueCodec{format: "YAML", jsonTarget: true}
	jsonBytes, err := jsonCodec.save("name: kivrix\ncount: 2\n")
	if err != nil || !json.Valid(jsonBytes) {
		t.Fatalf("YAML -> RedisJSON save failed: %q %v", jsonBytes, err)
	}
}

func TestPickleBytesFrozenSetAndBigInt(t *testing.T) {
	fs := pickletypes.NewFrozenSetFromSlice([]any{"a", "b"})
	bigNum, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	if got := pickleToJSON([]byte("hi")); got != "aGk=" {
		t.Fatalf("[]byte = %v", got)
	}
	if got := pickleToJSON(fs); !reflect.DeepEqual(got, []any{"a", "b"}) {
		t.Fatalf("*FrozenSet = %v", got)
	}
	if got := pickleToJSON(bigNum); got != json.Number("123456789012345678901234567890") {
		t.Fatalf("*big.Int = %#v", got)
	}
}

func TestBinaryFormatTruncatesAt64KiBAndAutoDisplayAllowsBinary(t *testing.T) {
	big := strings.Repeat("A", maxFormatBytes+10)
	out, err := formatValue(big, "Binary", "None")
	if err != nil || !strings.Contains(out, "truncated at 64 KiB") {
		t.Fatalf("Binary format >64KiB failed: len=%d err=%v", len(out), err)
	}
	bin := string([]byte{0xff, 0x00, 0xfe})
	if out, err := formatValueCustom(bin, "Raw", "Auto", ""); err != nil || out != bin {
		t.Fatalf("Auto display rejected raw binary: %q %v", out, err)
	}
}

func TestReadOnlyAllowsClusterAsking(t *testing.T) {
	if !readOnlyCommand([]any{"ASKING"}) {
		t.Fatal("readOnlyCommand must allow ASKING for cluster slot migration")
	}
}

func TestProxyValidationAndSOCKS5Auth(t *testing.T) {
	if _, _, err := validateProxyTarget("127.0.0.1:6379\r\nX-Injected: 1"); err == nil {
		t.Fatal("accepted CRLF in HTTP proxy target")
	}
	if _, _, err := validateProxyTarget("host with space:6379"); err == nil {
		t.Fatal("accepted whitespace in HTTP proxy target")
	}
	// Fake SOCKS5 proxy that selects unoffered auth method 2 when client offers only method 0.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var buf [4]byte
		_, _ = conn.Read(buf[:])
		_, _ = conn.Write([]byte{5, 2})
	}()
	if _, err := dialSOCKS5(context.Background(), ProxyConfig{Type: "socks5", Addr: ln.Addr().String()}, "127.0.0.1:6379"); err == nil {
		t.Fatal("SOCKS5 accepted unoffered auth method 2")
	}
}

func TestLimitedTextUTF8AndSentinelRedaction(t *testing.T) {
	got := limitedText("你好世界", 5)
	if !utf8.ValidString(got) || got != "你…" {
		t.Fatalf("limitedText split rune: %q (valid=%v)", got, utf8.ValidString(got))
	}
	rawBin := strings.Repeat("\x80", 400)
	if got := limitedText(rawBin, 300); len(got) != 300+len("…") {
		t.Fatalf("limitedText collapsed binary string to len=%d", len(got))
	}
	if !sensitiveCommand("SENTINEL", []string{"CONFIG", "SET", "sentinel-pass", "s3cret"}) {
		t.Fatal("SENTINEL CONFIG SET was not redacted")
	}
}

func TestFormatReplyNestingAndNewlines(t *testing.T) {
	var nested any = "leaf"
	for i := 0; i < 30; i++ {
		nested = []any{nested}
	}
	if got := formatReply(nested); strings.Contains(got, "truncated") || !strings.Contains(got, "leaf") {
		t.Fatalf("30-level nested reply truncated prematurely: %q", got)
	}
	if got := formatReply("\n\n"); got != "\n\n" {
		t.Fatalf("newline-only reply turned into %q", got)
	}
}

func TestCLIRedisNilIsNotError(t *testing.T) {
	mr := miniredis.RunT(t)
	h := newUIFlow(t)
	s := h.connect(mr.Addr(), "")
	s.setTool("cli")
	h.ui.Frame()
	entry := h.command("GET nonexistent-key-for-nil-test")
	if entry.err || entry.result != "(nil)" {
		t.Fatalf("GET nonexistent: err=%v result=%q", entry.err, entry.result)
	}
}

func TestStreamGroupPendingBusyAndKeyReset(t *testing.T) {
	st, mr := testStore(t)
	mr.XAdd("s1", "1-0", []string{"k", "v"})
	a := newApp()
	a.dispatch = func(fn func()) { fn() }
	s := testSession(a, st.cfg)
	s.store = *st
	s.valKey = "s1"
	s.val.Type = "stream"
	s.groupSelected = "g1"
	s.groupConsumers = []StreamConsumer{{Name: "c1"}}
	s.groupPending = []StreamPending{{ID: "1-0", Consumer: "c1"}}
	s.groupPendingMore = true
	s.groupPendingCursor = "1-0"

	// Switching keys clears stale stream group detail state.
	s.clearValue()
	if s.groupSelected != "" || len(s.groupConsumers) != 0 || len(s.groupPending) != 0 {
		t.Fatalf("stale group detail survived clearValue: %q %v %v", s.groupSelected, s.groupConsumers, s.groupPending)
	}

	// Changing group mid-loadMoreGroupPending must not wedge groupActionBusy.
	jobs := make(chan func(), 4)
	a.dispatch = func(fn func()) { jobs <- fn }
	s.valKey = "s1"
	s.groupSelected = "g1"
	s.groupPendingMore = true
	s.groupPendingCursor = "1-0"
	s.loadMoreGroupPending()
	s.groupSelected = "g2"
	select {
	case fn := <-jobs:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for loadMoreGroupPending")
	}
	if s.groupActionBusy {
		t.Fatal("groupActionBusy stayed wedged true after group switch")
	}
}

func TestTabCloseMidLoopNoDuplicateKeyPanic(t *testing.T) {
	a := newApp()
	a.prefs.Language = "en"
	for i := 0; i < 3; i++ {
		name := "srv-" + string(rune('a'+i))
		id := "s" + string(rune('0'+i))
		cfg := ConnConfig{Name: name, Addr: "127.0.0.1:6379"}
		s := newSession(a, Profile{ID: id, Name: name, Addr: cfg.Addr}, Store{cfg: cfg}, "")
		a.sessions = append(a.sessions, s)
	}
	a.active = 0
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("Close srv-a"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.sessions) != 2 {
		t.Fatalf("expected 2 remaining sessions, got %d", len(a.sessions))
	}
}

func TestSaveProfileKeepsConnSelSyncedAfterResort(t *testing.T) {
	a := newApp()
	a.profiles = []Profile{
		{ID: "p1", Name: "Alpha", Addr: "127.0.0.1:6379"},
		{ID: "p2", Name: "Beta", Addr: "127.0.0.1:6380"},
	}
	a.selProfile = "p1"
	a.connSel = 0
	a.fillConnForm(a.profiles[0])
	a.form.name = "Zeta"
	a.saveProfile()

	tt := ui.NewTester(a.view, 1180, 760)
	tt.Frame()
	if a.selProfile != "p1" || a.form.name != "Zeta" {
		t.Fatalf("selection jumped after rename/resort: selProfile=%q connSel=%d form.name=%q", a.selProfile, a.connSel, a.form.name)
	}
}

func TestRowDialogLockedAfterPrepareFailure(t *testing.T) {
	a := newApp()
	a.prefs.Language = "en"
	s := testSession(a, ConnConfig{Addr: "127.0.0.1:6379"})
	s.valKey = "h"
	s.val = Value{Type: "hash", Pairs: [][2]string{{"f", "raw"}}}
	a.rowOpen = true
	a.rowSessionID = s.id
	a.row = rowEdit{
		key:        "h",
		typ:        "hash",
		mode:       "edit",
		field:      "f",
		oldField:   "f",
		value:      "raw",
		loadFailed: true,
		err:        "choose a decoder with an encoder to edit",
	}
	tt := ui.NewTester(a.view, 1180, 760)
	_ = tt.Click("Save")
	tt.Frame()
	if a.row.busy || !a.rowOpen {
		t.Fatalf("Save ran despite loadFailed: busy=%v open=%v", a.row.busy, a.rowOpen)
	}
}

func TestUpdateRecheckAndInstallReentrancy(t *testing.T) {
	a := newApp()
	a.dispatch = func(fn func()) { fn() }
	restarts := 0
	origRestart := restartApp
	restartApp = func() { restarts++ }
	t.Cleanup(func() { restartApp = origRestart })

	a.updateReady = true
	a.installUpdate()
	a.installUpdate()
	if restarts != 1 {
		t.Fatalf("installUpdate triggered restart %d times, want 1", restarts)
	}
	if _, fn := a.updateAction(); fn != nil {
		t.Fatal("updateAction must disable Install and restart while restarting")
	}

	b := newApp()
	jobs := make(chan func(), 4)
	b.dispatch = func(fn func()) { jobs <- fn }
	b.availableUpdate = &appUpdate{version: "0.2.0"}
	origFind := findAppUpdate
	started := make(chan struct{})
	ch := make(chan struct{})
	findAppUpdate = func(ctx context.Context) (*appUpdate, error) {
		close(started)
		<-ch
		return nil, errors.New("network down")
	}
	t.Cleanup(func() { findAppUpdate = origFind })

	b.checkUpdates()
	<-started
	if label, action := b.updateAction(); label != "" || action != nil {
		t.Fatalf("stale update action shown during check: %q %v", label, action != nil)
	}
	close(ch)
	select {
	case fn := <-jobs:
		fn()
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for update check callback")
	}
	if b.availableUpdate != nil {
		t.Fatal("stale availableUpdate survived failed re-check")
	}
}

func TestPreferencesNormalizeDoesNotMutateCallerSlice(t *testing.T) {
	p := Preferences{
		CustomDecoders: []CustomDecoder{
			{Name: "", Command: "bad"},
			{Name: "ok", Command: "cat"},
		},
	}
	if err := savePreferences(filepath.Join(t.TempDir(), "prefs.json"), p); err != nil {
		t.Fatal(err)
	}
	if p.CustomDecoders[0].Name != "" || p.CustomDecoders[1].Name != "ok" {
		t.Fatalf("savePreferences mutated caller slice: %+v", p.CustomDecoders)
	}
}

func TestMigrationAtomicSecretPairAndOneTime(t *testing.T) {
	parent := t.TempDir()
	oldDir := filepath.Join(parent, "Redis Pilot")
	newDir := filepath.Join(parent, "Kivrix")
	if err := os.MkdirAll(oldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(newDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Legacy dir has vault + key + an unrelated >4 MiB file.
	_ = os.WriteFile(filepath.Join(oldDir, "profiles.json"), []byte(`[{"id":"p1"}]`), 0o600)
	_ = os.WriteFile(filepath.Join(oldDir, "secrets.vault"), []byte("old-vault"), 0o600)
	_ = os.WriteFile(filepath.Join(oldDir, "secrets.key"), []byte("old-key"), 0o600)
	_ = os.WriteFile(filepath.Join(oldDir, "huge-unrelated.log"), bytes.Repeat([]byte("x"), maxProfileBytes+10), 0o600)
	// Target already has a fresh secrets.key -> must NOT copy mismatched old secrets.vault!
	_ = os.WriteFile(filepath.Join(newDir, "secrets.key"), []byte("new-key"), 0o600)

	if err := migrateLegacyUserData(newDir); err != nil {
		t.Fatalf("migration failed on unrelated large file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(newDir, "secrets.vault")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("mismatched legacy secrets.vault was copied beside new secrets.key: %v", err)
	}
	if _, err := os.Stat(filepath.Join(newDir, "profiles.json")); err != nil {
		t.Fatalf("profiles.json was not migrated: %v", err)
	}
	// Deleting profiles.json must not resurrect it on next startup.
	if err := os.Remove(filepath.Join(newDir, "profiles.json")); err != nil {
		t.Fatal(err)
	}
	if err := migrateLegacyUserData(newDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(newDir, "profiles.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("deleted profiles.json was resurrected on second launch: %v", err)
	}
}

func TestMenuNoWebReloadAndShortcutsWithPrefsOpen(t *testing.T) {
	a := newApp()
	m := a.applicationMenu()
	var hasWebReload bool
	var walk func(items []*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, item := range items {
			if item.Role == mygo.RoleReload || item.Role == mygo.RoleViewMenu {
				hasWebReload = true
			}
			walk(item.Submenu)
		}
	}
	walk(m.Items())
	if hasWebReload {
		t.Fatal("applicationMenu must not include web-only RoleViewMenu/RoleReload")
	}

	// Main-window shortcuts must still fire when separate Settings window is open.
	a.prefsOpen = true
	a.prefs.SidebarHidden = false
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	if !a.prefs.SidebarHidden {
		t.Fatal("Cmd+B was blocked while prefsOpen was true")
	}
}

func TestI18nTooltipsValidationAndNoPaletteDoubleTranslate(t *testing.T) {
	a := newApp()
	a.prefs.Language = "zh-Hans"
	for _, wt := range workTools {
		if got := a.tr(wt.tip); got == wt.tip {
			t.Fatalf("workTool tooltip %q was not translated in zh-Hans", wt.tip)
		}
	}
	for _, p := range []Profile{
		{Addr: "127.0.0.1:6379", ConnectionOptions: ConnectionOptions{Network: "bad"}},
		{Addr: "/tmp/r.sock", ConnectionOptions: ConnectionOptions{Network: "unix"}, SSH: SSHConfig{Enabled: true}},
		{Addr: "127.0.0.1:6379", ConnectionOptions: ConnectionOptions{ConnectTimeout: -1}},
		{Addr: "127.0.0.1:6379", ConnectionOptions: ConnectionOptions{ScanSize: 200000}},
		{Addr: "127.0.0.1:6379", DB: -1},
		{Addr: "127.0.0.1:6379", ConnectionOptions: ConnectionOptions{DBs: []int{-1}}},
		{Addr: "127.0.0.1:6379", ConnectionOptions: ConnectionOptions{DBAliases: map[int]string{-1: "bad"}}},
	} {
		key := validateOptions(p)
		if key == "" {
			t.Fatalf("expected validation error for %+v", p)
		}
		if got := a.tr(key); got == key {
			t.Fatalf("validation error %q was not translated in zh-Hans", key)
		}
	}
	if a.tr("Element") == "Element" || a.tr("Creating…") == "Creating…" {
		t.Fatal("Element or Creating… missing zh-Hans translation")
	}
	// Literal "%s" key name must not be double-translated into "{key}" in the palette.
	a.prefs.Language = "en"
	a.profiles = []Profile{{ID: "p1", Name: "Local", Addr: "127.0.0.1:6379"}}
	a.recentKeys = []recentKey{{profileID: "p1", db: 0, key: "%s"}}
	a.paletteOpen = true
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("Recent key: %s") {
		t.Fatalf("palette double-translated literal %%s key: %v", tt.Texts())
	}
}

type rejectKeepTTLHook struct{}

func (rejectKeepTTLHook) DialHook(next redis.DialHook) redis.DialHook { return next }
func (rejectKeepTTLHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		args := cmd.Args()
		if len(args) >= 4 && strings.EqualFold(fmt.Sprint(args[0]), "set") {
			for _, a := range args[3:] {
				if strings.EqualFold(fmt.Sprint(a), "keepttl") {
					err := errors.New("ERR syntax error")
					cmd.SetErr(err)
					return err
				}
			}
		}
		return next(ctx, cmd)
	}
}
func (rejectKeepTTLHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

func TestSetStringRedis5FallbackWithoutKeepTTL(t *testing.T) {
	st, mr := testStore(t)
	st.client.AddHook(rejectKeepTTLHook{})
	ctx := context.Background()

	// Key with TTL: value updated and TTL preserved when KEEPTTL returns ERR syntax error.
	mr.Set("expiring", "old")
	mr.SetTTL("expiring", 90*time.Second)
	if err := st.SetString(ctx, "expiring", "new-value"); err != nil {
		t.Fatalf("SetString with TTL failed on Redis 5 fallback: %v", err)
	}
	if got, _ := mr.Get("expiring"); got != "new-value" {
		t.Fatalf("value = %q, want new-value", got)
	}
	if ttl := mr.TTL("expiring"); ttl <= 30*time.Second || ttl > 90*time.Second {
		t.Fatalf("TTL was not preserved: %v", ttl)
	}

	// Persistent key (no TTL): value updated and stays persistent.
	mr.Set("persistent", "old")
	if err := st.SetString(ctx, "persistent", "updated"); err != nil {
		t.Fatalf("SetString persistent failed on Redis 5 fallback: %v", err)
	}
	if got, _ := mr.Get("persistent"); got != "updated" {
		t.Fatalf("value = %q, want updated", got)
	}
	if ttl := mr.TTL("persistent"); ttl != 0 {
		t.Fatalf("persistent key gained unexpected TTL: %v", ttl)
	}
}
