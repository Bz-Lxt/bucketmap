package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/engine"
	"github.com/Bz-Lxt/bucketmap/httpapi"
)

func newServer(t *testing.T) (*httpapi.Server, *engine.Engine) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Web: "web"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return httpapi.New(eng, ":0"), eng
}

func do(t *testing.T, s *httpapi.Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, req)
	return w
}

func TestHealth(t *testing.T) {
	s, _ := newServer(t)
	w := do(t, s, "GET", "/health", "")
	if w.Code != 200 {
		t.Fatalf("health code = %d, want 200", w.Code)
	}
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["status"] != "ok" {
		t.Fatalf("status = %v", m["status"])
	}
}

func TestIndex(t *testing.T) {
	s, _ := newServer(t)
	w := do(t, s, "GET", "/", "")
	if w.Code != 200 {
		t.Fatalf("index code = %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "bucketmap") {
		t.Fatalf("index body missing title: %q", w.Body.String())
	}
}

func TestNodesJoinLocate(t *testing.T) {
	s, _ := newServer(t)
	w := do(t, s, "POST", "/v1/nodes", `{"node":"a","weight":1}`)
	if w.Code != 201 {
		t.Fatalf("join code = %d body %s", w.Code, w.Body.String())
	}
	w = do(t, s, "GET", "/v1/nodes", "")
	if w.Code != 200 {
		t.Fatalf("nodes code = %d", w.Code)
	}
	w = do(t, s, "GET", "/v1/locate?key=hello", "")
	if w.Code != 200 {
		t.Fatalf("locate code = %d body %s", w.Code, w.Body.String())
	}
}

func TestLeaveViaDelete(t *testing.T) {
	s, _ := newServer(t)
	do(t, s, "POST", "/v1/nodes", `{"node":"a","weight":1}`)
	w := do(t, s, "DELETE", "/v1/nodes?node=a", "")
	if w.Code != 200 {
		t.Fatalf("leave code = %d body %s", w.Code, w.Body.String())
	}
}

func TestLocateEmptyRing(t *testing.T) {
	s, _ := newServer(t)
	w := do(t, s, "GET", "/v1/locate?key=hello", "")
	if w.Code != 409 {
		t.Fatalf("empty locate code = %d, want 409", w.Code)
	}
}

func TestNotFound(t *testing.T) {
	s, _ := newServer(t)
	w := do(t, s, "GET", "/nope", "")
	if w.Code != 404 {
		t.Fatalf("notfound code = %d, want 404", w.Code)
	}
}
