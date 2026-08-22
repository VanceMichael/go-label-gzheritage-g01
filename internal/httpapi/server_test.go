package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/VanceMichael/gzheritage/internal/app"
	"github.com/VanceMichael/gzheritage/internal/config"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthAndReadinessExposeOperationalState(t *testing.T) {
	cfg := config.Config{Database: t.TempDir() + "/http.db", Addr: "127.0.0.1:0"}
	rt, err := app.Build(context.Background(), cfg, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())
	h := rt.Server.Handler()
	for _, path := range []string{"/healthz", "/readyz"} {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s=%d", path, w.Code)
		}
	}
}
func TestLoginReturnsTokenAndLogoutRevokesIt(t *testing.T) {
	cfg := config.Config{Database: t.TempDir() + "/auth.db", Addr: "127.0.0.1:0", SessionTTL: time.Hour}
	rt, err := app.Build(context.Background(), cfg, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())
	h := rt.Server.Handler()
	body, _ := json.Marshal(map[string]string{"email": "supervisor@gzheritage.local", "password": "heritage-demo"})
	r := httptest.NewRequest(http.MethodPost, "/v1/login", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatalf("login=%d body=%s", w.Code, w.Body)
	}
	var result struct{ Token string }
	json.Unmarshal(w.Body.Bytes(), &result)
	if result.Token == "" {
		t.Fatal("token missing")
	}
	logout := httptest.NewRequest(http.MethodPost, "/v1/logout", nil)
	logout.Header.Set("Authorization", "Bearer "+result.Token)
	lw := httptest.NewRecorder()
	h.ServeHTTP(lw, logout)
	if lw.Code != 204 {
		t.Fatalf("logout=%d", lw.Code)
	}
	again := httptest.NewRequest(http.MethodGet, "/v1/audit/timeline", nil)
	again.Header.Set("Authorization", "Bearer "+result.Token)
	aw := httptest.NewRecorder()
	h.ServeHTTP(aw, again)
	if aw.Code != 403 {
		t.Fatalf("revoked=%d", aw.Code)
	}
}
func TestProtectedEndpointRejectsMissingCredentials(t *testing.T) {
	rt, err := app.Build(context.Background(), config.Config{Database: t.TempDir() + "/auth.db"}, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer rt.Shutdown(context.Background())
	r := httptest.NewRequest(http.MethodGet, "/v1/audit/timeline", nil)
	w := httptest.NewRecorder()
	rt.Server.Handler().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("status=%d", w.Code)
	}
}
