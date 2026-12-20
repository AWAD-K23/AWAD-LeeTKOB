package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestConfigureDeadline(t *testing.T) {
	f := newDeadlineFixture(t)
	path := "/labs/" + f.lab + "/deadline"
	// No implicit default: missing, null and unknown fields must be refused.
	for _, body := range []string{`{}`, `{"deadline":null}`, `{"deadline":""}`, `{"deadline":"2030-02-30T00:00:00Z"}`, `{"deadline":"2030-06-01T12:00:00Z","actor":"other"}`} {
		requireStatus(t, f.request("POST", path, body), 400)
	}
	out := f.request("POST", path, `{"deadline":"2030-06-01T19:00:00+07:00"}`)
	requireStatus(t, out, 200)
	var stored, next time.Time
	var old *time.Time
	var actor string
	var at time.Time
	if err := f.db.QueryRow(context.Background(), `SELECT l.deadline,h.previous_deadline,h.new_deadline,h.configured_by::text,h.configured_at
 FROM labs l JOIN lab_deadline_history h ON h.lab_id=l.id WHERE l.id=$1`, f.lab).Scan(&stored, &old, &next, &actor, &at); err != nil {
		t.Fatal(err)
	}
	want := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	if !stored.Equal(want) || !next.Equal(want) || old != nil || actor != f.ta || at.IsZero() {
		t.Fatalf("invalid durable audit: stored=%v old=%v new=%v actor=%s at=%v", stored, old, next, actor, at)
	}
	out = f.request("POST", path, `{"deadline":"2040-01-01T00:00:00Z"}`)
	requireStatus(t, out, 409)
	if !strings.Contains(out.Body.String(), "/deadline-already-set") {
		t.Fatal(out.Body.String())
	}
	var count int
	if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM lab_deadline_history WHERE lab_id=$1`, f.lab).Scan(&count); err != nil || count != 1 {
		t.Fatalf("repeat wrote history: count=%d error=%v", count, err)
	}
	if err := f.db.QueryRow(context.Background(), `SELECT deadline FROM labs WHERE id=$1`, f.lab).Scan(&stored); err != nil || !stored.Equal(want) {
		t.Fatalf("repeat changed deadline: %v %v", stored, err)
	}
}

func TestConfigureDeadlineAccess(t *testing.T) {
	f := newDeadlineFixture(t)
	student, otherTA := uuid.NewString(), uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student'),($3,$4,'unused','ta')`,
		student, student+"@example.test", otherTA, otherTA+"@example.test")
	for _, tc := range []struct {
		name, user, origin string
		status             int
	}{
		{"anonymous", "", f.server.Origin, 401},
		{"student", student, f.server.Origin, 403},
		{"other class TA", otherTA, f.server.Origin, 404},
		{"bad origin", f.ta, "http://other.example", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/labs/"+f.lab+"/deadline", strings.NewReader(`{"deadline":"2030-06-01T12:00:00Z"}`))
			req.Header.Set("Origin", tc.origin)
			if tc.user != "" {
				ctx, err := f.server.Sessions.Load(context.Background(), "")
				if err != nil {
					t.Fatal(err)
				}
				f.server.Sessions.Put(ctx, "user_id", tc.user)
				token, _, err := f.server.Sessions.Commit(ctx)
				if err != nil {
					t.Fatal(err)
				}
				req.AddCookie(&http.Cookie{Name: f.cookie.Name, Value: token})
			}
			out := httptest.NewRecorder()
			f.server.Routes().ServeHTTP(out, req)
			requireStatus(t, out, tc.status)
		})
	}
	var deadline *time.Time
	if err := f.db.QueryRow(context.Background(), `SELECT deadline FROM labs WHERE id=$1`, f.lab).Scan(&deadline); err != nil || deadline != nil {
		t.Fatalf("denied caller wrote deadline: %v %v", deadline, err)
	}
	var count int
	if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM lab_deadline_history`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("denied caller wrote audit: %d %v", count, err)
	}
}

func (f *deadlineFixture) readProgress(t *testing.T) publicationProgress {
	t.Helper()
	out := f.request("GET", "/labs/"+f.lab+"/publication", "")
	requireStatus(t, out, 200)
	var p publicationProgress
	if err := json.Unmarshal(out.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return p
}
