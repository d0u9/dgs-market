package httpserver

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHostAndRoutes(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	srv := New(ok, Options{AllowedHosts: []string{"dash.example.test"}}, slog.New(slog.DiscardHandler))
	for _, c := range []struct {
		host, path string
		want       int
	}{
		{"dash.example.test", SyncPath, http.StatusOK},
		{"DASH.example.test:8080", SyncPath, http.StatusOK},
		{"other.example.test", SyncPath, http.StatusForbidden},
		{"", SyncPath, http.StatusForbidden},
		{"dash.example.test", "/other", http.StatusNotFound},
	} {
		r := httptest.NewRequest(http.MethodPost, c.path, nil)
		r.Host = c.host
		w := httptest.NewRecorder()
		srv.Handler.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s%s: status %d, want %d", c.host, c.path, w.Code, c.want)
		}
	}
}

// TestRefusedHostIsLogged: at Debug, and without the name that was sent.
func TestRefusedHostIsLogged(t *testing.T) {
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	refuse := checkHost([]string{"dash.example.test"}, log, http.NotFoundHandler())
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "other.example.test"
	refuse.ServeHTTP(httptest.NewRecorder(), r)
	if got := logs.String(); !strings.Contains(got, "level=DEBUG") || !strings.Contains(got, "status=403") || strings.Contains(got, r.Host) {
		t.Errorf("logged %q", got)
	}
}

// TestServerMessages: the standard library's messages are logged at Debug,
// without the visitor's address.
func TestServerMessages(t *testing.T) {
	for _, visitor := range []string{"127.0.0.1:4000", "[::1]:4000"} {
		var logs bytes.Buffer
		log := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
		srv := New(http.NotFoundHandler(), Options{}, log)
		srv.ErrorLog.Printf("http: panic serving %s: broken", visitor)
		if got := logs.String(); !strings.Contains(got, "level=DEBUG") || !strings.Contains(got, "broken") || strings.Contains(got, visitor) {
			t.Errorf("logged %q", got)
		}
	}
}
