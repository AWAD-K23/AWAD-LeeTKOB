package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVersionEndpoint(t *testing.T) {
	for _, tc := range []struct {
		name        string
		buildCommit string
		want        string
	}{
		{name: "configured commit", buildCommit: "abc1234", want: "abc1234"},
		{name: "default when empty", buildCommit: "", want: "dev"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Server{BuildCommit: tc.buildCommit}
			req := httptest.NewRequest(http.MethodGet, "/version", nil)
			rec := httptest.NewRecorder()
			s.version(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Fatalf("Cache-Control = %q, want no-store", got)
			}
			var body struct {
				Commit string `json:"commit"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json: %v", err)
			}
			if body.Commit != tc.want {
				t.Fatalf("commit = %q, want %q", body.Commit, tc.want)
			}
		})
	}
}
