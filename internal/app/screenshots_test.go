package app

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// TestGenerateDocScreenshots renders Retina (2x) screenshots for README.md and
// docs/images/ when KIVRIX_UPDATE_SCREENSHOTS=1 is set.
func TestGenerateDocScreenshots(t *testing.T) {
	if os.Getenv("KIVRIX_UPDATE_SCREENSHOTS") != "1" {
		t.Skip("set KIVRIX_UPDATE_SCREENSHOTS=1 to regenerate docs/images screenshots")
	}
	outDir := filepath.Join("..", "..", "docs", "images")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	jsonPayload := "{\n" +
		"  \"uid\": 9041,\n" +
		"  \"handle\": \"kai.cui\",\n" +
		"  \"role\": \"platform_admin\",\n" +
		"  \"region\": \"ap-northeast-1\",\n" +
		"  \"mfa_verified\": true,\n" +
		"  \"scopes\": [\"keys:read\", \"keys:write\", \"cluster:inspect\"],\n" +
		"  \"issued_at\": \"2026-12-19T07:12:40Z\"\n" +
		"}"

	makeApp := func(style themeStyle, dark bool, showHash, showDrawer bool) (*App, *ui.Tester) {
		a := newApp()
		a.prefs.Style = string(style)
		if dark {
			a.prefs.Theme = "Dark"
		} else {
			a.prefs.Theme = "Light"
		}
		prodCfg := ConnConfig{
			Name:              "prod-redis-01",
			Addr:              "10.42.0.18:6379",
			Mode:              "cluster",
			ConnectionOptions: ConnectionOptions{Environment: "Production"},
		}
		prod := a.openSession(Profile{
			ID:                "prod-redis-01",
			Name:              "prod-redis-01",
			Addr:              "10.42.0.18:6379",
			Mode:              "cluster",
			ConnectionOptions: ConnectionOptions{Environment: "Production"},
		}, Store{cfg: prodCfg}, "Redis 8.12.2 · Cluster")
		prod.dbKeys = map[int]int64{0: 14820, 1: 420}
		prod.statusInfo = map[string]map[string]string{
			"stats": {"instantaneous_ops_per_sec": "18420"},
		}
		prod.statusHistory = []statusSample{
			{clients: 112, input: 18, output: 24},
			{clients: 124, input: 24, output: 30},
			{clients: 118, input: 20, output: 28},
			{clients: 138, input: 34, output: 42},
			{clients: 146, input: 30, output: 48},
			{clients: 142, input: 36, output: 46},
			{clients: 156, input: 44, output: 54},
		}
		for _, k := range []string{
			"user:session:9041",
			"user:session:9042",
			"user:profile:9041",
			"order:cart:2026",
			"order:invoice:8821",
			"rate:limit:api",
			"stream:events:pay",
			"cache:catalog:featured",
		} {
			prod.keys.add(k)
		}
		prod.outline.Open.Add("user")
		prod.outline.Open.Add("user:session")
		prod.outline.Open.Add("order")

		if showHash {
			prod.outline.Open.Add("order:cart")
			prod.sel.Add("order:cart:2026")
			prod.valKey = "order:cart:2026"
			prod.val = Value{
				Type: "hash",
				TTL:  5*time.Hour + 10*time.Minute,
				Size: 5,
				Pairs: [][2]string{
					{"currency", "CNY"},
					{"subtotal_cents", "128900"},
					{"coupon_code", "WINTER26"},
					{"warehouse", "sh-east-02"},
					{"updated_by", "checkout-svc-v4"},
				},
			}
		} else {
			prod.sel.Add("user:session:9041")
			prod.valKey = "user:session:9041"
			prod.val = Value{
				Type: "string",
				Str:  jsonPayload,
				TTL:  42*time.Minute + 18*time.Second,
				Size: int64(len(jsonPayload)),
			}
			prod.strEditor.Buffer = editor.NewBuffer(jsonPayload)
			prod.strEditor.Buffer.SetLanguage(sniffLanguage(jsonPayload))
			prod.strEditor.Buffer.MarkSaved()
		}
		prod.cliEntries = []cliEntry{
			{command: "TTL user:session:9041", result: "(integer) 2538"},
			{command: "HGET order:cart:2026 coupon_code", result: "\"WINTER26\""},
			{command: "PING", result: "PONG"},
		}
		prod.bentoDrawerOpen = showDrawer

		localCfg := ConnConfig{
			Name:              "local-dev",
			Addr:              "127.0.0.1:6379",
			ConnectionOptions: ConnectionOptions{Environment: "Development"},
		}
		a.openSession(Profile{
			ID:                "local-dev",
			Name:              "local-dev",
			Addr:              "127.0.0.1:6379",
			ConnectionOptions: ConnectionOptions{Environment: "Development"},
		}, Store{cfg: localCfg}, "Redis 8.12.2")
		a.active = 0

		tt := ui.NewTester(a.view, 1180, 760)
		tt.SetScale(2)
		tt.SetDark(dark)
		tt.Frame()
		tt.Frame()
		return a, tt
	}

	writePNG := func(name string, tt *ui.Tester) {
		path := filepath.Join(outDir, name)
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	_, obs := makeApp(styleObsidian, true, false, false)
	writePNG("kivrix.png", obs)
	writePNG("theme-obsidian.png", obs)

	_, ate := makeApp(styleAtelier, false, false, false)
	writePNG("theme-atelier.png", ate)

	_, ben := makeApp(styleBento, true, true, true)
	writePNG("theme-bento.png", ben)

	_, term := makeApp(styleTerminal, true, false, false)
	writePNG("theme-terminal.png", term)
}
