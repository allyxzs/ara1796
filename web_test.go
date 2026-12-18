package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealth(t *testing.T) {
	rec := get(t, "/api/health")
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["ok"] != true || body["agente"] != "ara1796" || body["porta"] != float64(17960) {
		t.Fatalf("health = %v", body)
	}
}

func TestDemoAndPlanEndpoints(t *testing.T) {
	rec := get(t, "/api/demo")
	var r Report
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.Weeks != 44 || len(r.Events) != 11 {
		t.Fatalf("demo: weeks=%d events=%d", r.Weeks, len(r.Events))
	}
	raw, _ := json.Marshal(DemoInput())
	post := httptest.NewRecorder()
	handler().ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(string(raw))))
	if post.Code != 200 {
		t.Fatalf("POST /api/plan = %d: %s", post.Code, post.Body)
	}
	bad := httptest.NewRecorder()
	handler().ServeHTTP(bad, httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(`{"weeks":2}`)))
	if bad.Code != 400 {
		t.Fatalf("invalid plan = %d, want 400", bad.Code)
	}
	if get(t, "/api/plan").Code != 405 {
		t.Fatal("GET /api/plan should be 405")
	}
	if get(t, "/nope").Code != 404 {
		t.Fatal("unknown path should be 404")
	}
}

func i18nKeys(t *testing.T, start, end string) map[string]bool {
	t.Helper()
	i := strings.Index(pageHTML, start)
	j := strings.Index(pageHTML, end)
	if i < 0 || j <= i {
		t.Fatalf("dictionary block %q..%q not found", start, end)
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^([a-zA-Z_]+):"`).FindAllStringSubmatch(pageHTML[i:j], -1) {
		keys[m[1]] = true
	}
	return keys
}

func TestPageTrilingual(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		`localStorage.getItem("ara1796-lang")||"en"`, `localStorage.setItem("ara1796-lang"`,
		`document.documentElement.lang`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	en := i18nKeys(t, "\nen:{\n", "\n},\npt:{")
	pt := i18nKeys(t, "\npt:{\n", "\n},\nes:{")
	es := i18nKeys(t, "\nes:{\n", "\n}};")
	if len(en) < 40 {
		t.Fatalf("only %d EN keys", len(en))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Errorf("key %q missing in pt=%v es=%v", k, pt[k], es[k])
		}
	}
	if len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for _, code := range []string{"add_break", "space_peaks", "rebuild_after_break",
		"split_same_day", "taper_before_peak", "recovery_after_peak", "plan_key_dates",
		"reduce_load", "balanced"} {
		if !en["rec_"+code] {
			t.Errorf("missing translation for rec_%s", code)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	files := map[string][]string{
		"README.md":       {"README.pt-BR.md", "README.es.md", "assets/demo.gif", "127.0.0.1:17960"},
		"README.pt-BR.md": {"README.md", "README.es.md", "assets/demo.gif", "127.0.0.1:17960"},
		"README.es.md":    {"README.md", "README.pt-BR.md", "assets/demo.gif", "127.0.0.1:17960"},
	}
	for name, needles := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, n := range needles {
			if !strings.Contains(string(raw), n) {
				t.Errorf("%s missing %s", name, n)
			}
		}
	}
}
