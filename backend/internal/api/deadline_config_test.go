package api

import (
	"context"
	"encoding/json"
	"fmt"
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

func TestConfigureDeadlineRefusesEverPublished(t *testing.T) {
	for _, active := range []bool{true, false} {
		t.Run(fmt.Sprintf("active=%t", active), func(t *testing.T) {
			f := newDeadlineFixture(t)
			f.exec(t, `INSERT INTO lab_publications(lab_id,revision,published_by,active) VALUES($1,1,$2,$3)`, f.lab, f.ta, active)
			out := f.request("POST", "/labs/"+f.lab+"/deadline", `{"deadline":"2030-06-01T12:00:00Z"}`)
			requireStatus(t, out, 409)
			if !strings.Contains(out.Body.String(), "/lab-already-published") {
				t.Fatal(out.Body.String())
			}
			var deadline *time.Time
			var history int
			var stillActive bool
			if err := f.db.QueryRow(context.Background(), `SELECT deadline,
 (SELECT count(*) FROM lab_deadline_history WHERE lab_id=$1),
 (SELECT active FROM lab_publications WHERE lab_id=$1 AND revision=1) FROM labs WHERE id=$1`, f.lab).Scan(&deadline, &history, &stillActive); err != nil {
				t.Fatal(err)
			}
			if deadline != nil || history != 0 || stillActive != active {
				t.Fatal("configuration mutated a previously published lab")
			}
		})
	}
}

func TestConfigureDeadlineConcurrent(t *testing.T) {
	f := newDeadlineFixture(t)
	start := make(chan struct{})
	results := make(chan *httptest.ResponseRecorder, 2)
	for _, body := range []string{`{"deadline":"2030-01-01T00:00:00Z"}`, `{"deadline":"2040-01-01T00:00:00Z"}`} {
		go func() {
			<-start
			results <- f.request("POST", "/labs/"+f.lab+"/deadline", body)
		}()
	}
	close(start)
	codes := map[int]int{}
	for range 2 {
		codes[(<-results).Code]++
	}
	if codes[200] != 1 || codes[409] != 1 {
		t.Fatalf("exactly one update must win: %v", codes)
	}
	var count int
	var consistent bool
	if err := f.db.QueryRow(context.Background(), `SELECT count(*),bool_and(h.new_deadline=l.deadline)
 FROM lab_deadline_history h JOIN labs l ON l.id=h.lab_id WHERE l.id=$1`, f.lab).Scan(&count, &consistent); err != nil || count != 1 || !consistent {
		t.Fatalf("audit and final deadline disagree: count=%d consistent=%t error=%v", count, consistent, err)
	}
}

func TestConfigureDeadlineRacesPublish(t *testing.T) {
	f := newDeadlineFixture(t)
	f.server.Now = func() time.Time { return time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC) }
	p := f.readProgress(t)
	start := make(chan struct{})
	configured := make(chan *httptest.ResponseRecorder, 1)
	published := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		<-start
		configured <- f.request("POST", "/labs/"+f.lab+"/deadline", `{"deadline":"2029-01-01T00:00:00Z"}`)
	}()
	go func() {
		<-start
		published <- f.request("POST", "/labs/"+f.lab+"/publish", fmt.Sprintf(`{"reviewRevision":%d}`, p.Revision))
	}()
	close(start)
	requireStatus(t, <-configured, 200)
	result := <-published
	if result.Code != 200 && (result.Code != 409 || !strings.Contains(result.Body.String(), "/deadline-required")) {
		t.Fatalf("non-serializable Publish result: %d %s", result.Code, result.Body)
	}
	var audits, publications int
	if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM lab_deadline_history WHERE lab_id=$1),
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1)`, f.lab).Scan(&audits, &publications); err != nil {
		t.Fatal(err)
	}
	if audits != 1 || (result.Code == 200 && publications != 1) || (result.Code == 409 && publications != 0) {
		t.Fatalf("partial/contradictory state: status=%d audits=%d publications=%d", result.Code, audits, publications)
	}
}

func TestPublicationDeadlineReadiness(t *testing.T) {
	now := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name                 string
		deadline             *time.Time
		canSet, reached, can bool
	}{
		{"missing", nil, true, false, false},
		{"future", timePointer(now.Add(time.Microsecond)), false, false, false},
		{"at", timePointer(now), false, true, true},
		{"past", timePointer(now.Add(-time.Microsecond)), false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeadlineFixture(t)
			f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, tc.deadline)
			f.server.Now = func() time.Time { return now }
			out := f.request("GET", "/labs/"+f.lab+"/publication", "")
			requireStatus(t, out, 200)
			var data map[string]any
			if err := json.Unmarshal(out.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			for field, want := range map[string]bool{"canSetDeadline": tc.canSet, "deadlineReached": tc.reached, "canPublish": tc.can} {
				if got, present := data[field]; !present || got != want {
					t.Errorf("%s: got %v present=%t want %t", field, got, present, want)
				}
			}
			if _, present := data["deadline"]; !present {
				t.Error("deadline must be present even when null")
			}
		})
	}
}

func TestPublicationDeadlineRecoveryExplainsHistoricalPublication(t *testing.T) {
	f := newDeadlineFixture(t)
	f.exec(t, `INSERT INTO lab_publications(lab_id,revision,published_by,active) VALUES($1,1,$2,false)`, f.lab, f.ta)
	out := f.request("GET", "/labs/"+f.lab+"/publication", "")
	requireStatus(t, out, 200)
	var data map[string]any
	if err := json.Unmarshal(out.Body.Bytes(), &data); err != nil {
		t.Fatal(err)
	}
	if got, ok := data["previouslyPublished"].(bool); !ok || !got {
		t.Fatalf("historical publication must explain recovery refusal: %v", data)
	}
	if got, ok := data["canSetDeadline"].(bool); !ok || got {
		t.Fatalf("historical publication must not permit recovery: %v", data)
	}
}

func timePointer(value time.Time) *time.Time { return &value }
