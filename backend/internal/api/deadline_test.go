package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// All HTTP handlers, sessions and persistence are real; only time is controlled.
type deadlineFixture struct {
	db             *pgxpool.Pool
	server         *Server
	class, ta, lab string
	cookie         *http.Cookie
}

func newDeadlineFixture(t *testing.T) *deadlineFixture {
	t.Helper()
	db := publicationDB(t)
	f := &deadlineFixture{db: db, class: uuid.NewString(), ta: uuid.NewString(), lab: uuid.NewString()}
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','ta')`, f.ta, f.ta+"@example.test")
	f.exec(t, `INSERT INTO classes(id,name) VALUES($1,'Deadline test')`, f.class)
	f.exec(t, `INSERT INTO class_tas(class_id,ta_id) VALUES($1,$2)`, f.class, f.ta)
	f.exec(t, `INSERT INTO labs(id,title,class_id) VALUES($1,'Legacy lab',$2)`, f.lab, f.class)
	store := pgxstore.NewWithCleanupInterval(db, 0)
	t.Cleanup(store.StopCleanup)
	sessions := scs.New()
	sessions.Store = store
	ctx, err := sessions.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	sessions.Put(ctx, "user_id", f.ta)
	token, _, err := sessions.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f.cookie = &http.Cookie{Name: sessions.Cookie.Name, Value: token}
	f.server = &Server{DB: db, Sessions: sessions, Origin: "http://localhost:5173"}
	return f
}

func (f *deadlineFixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(context.Background(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *deadlineFixture) request(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Origin", f.server.Origin)
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(f.cookie)
	out := httptest.NewRecorder()
	f.server.Routes().ServeHTTP(out, req)
	return out
}

func requireStatus(t *testing.T, out *httptest.ResponseRecorder, want int) {
	t.Helper()
	if out.Code != want {
		t.Fatalf("want HTTP %d, got %d: %s", want, out.Code, out.Body)
	}
}

// Catches rejection, dropped persistence, fabricated defaults and permissive JSON.
func TestCreateLabDeadline(t *testing.T) {
	f := newDeadlineFixture(t)
	const body = `{"title":"Timed lab","statement":"Print one","tests":[{"input":"","expectedOutput":"1"}],"constraints":[{"description":"Use recursion","deduction":2}]%s}`
	for _, tc := range []struct {
		name, field, instant string
		status               int
	}{
		{"offset instant", `,"deadline":"2030-06-01T19:00:00+07:00"`, "2030-06-01T12:00:00Z", 201},
		{"fractional UTC", `,"deadline":"2030-06-01T12:00:00.123456Z"`, "2030-06-01T12:00:00.123456Z", 201},
		{"omitted compatible", "", "", 201},
		{"null", `,"deadline":null`, "", 400},
		{"empty", `,"deadline":""`, "", 400},
		{"invalid date", `,"deadline":"2030-02-30T12:00:00Z"`, "", 400},
		{"missing offset", `,"deadline":"2030-06-01T12:00:00"`, "", 400},
		{"one digit hour", `,"deadline":"2030-06-01T2:00:00Z"`, "", 400},
		{"comma fraction", `,"deadline":"2030-06-01T12:00:00,5Z"`, "", 400},
		{"invalid offset hour", `,"deadline":"2030-06-01T12:00:00+24:00"`, "", 400},
		{"invalid offset minute", `,"deadline":"2030-06-01T12:00:00+07:60"`, "", 400},
		{"zero", `,"deadline":"0001-01-01T00:00:00Z"`, "", 400},
		{"year zero", `,"deadline":"0000-01-01T00:00:00Z"`, "", 400},
		{"number", `,"deadline":123`, "", 400},
		{"object", `,"deadline":{}`, "", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var before int
			if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM labs`).Scan(&before); err != nil {
				t.Fatal(err)
			}
			out := f.request("POST", "/classes/"+f.class+"/labs", fmt.Sprintf(body, tc.field))
			requireStatus(t, out, tc.status)
			if tc.status != 201 {
				if !strings.Contains(out.Body.String(), "/invalid-request") {
					t.Fatal(out.Body.String())
				}
				var after int
				if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM labs`).Scan(&after); err != nil || after != before {
					t.Fatalf("invalid create persisted lab: before=%d after=%d error=%v", before, after, err)
				}
				return
			}
			var created struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(out.Body.Bytes(), &created); err != nil {
				t.Fatal(err)
			}
			var stored *time.Time
			if err := f.db.QueryRow(context.Background(), `SELECT deadline FROM labs WHERE id=$1`, created.ID).Scan(&stored); err != nil {
				t.Fatal(err)
			}
			if tc.instant == "" {
				if stored != nil {
					t.Fatalf("omission fabricated a deadline: %v", stored)
				}
			} else {
				want, err := time.Parse(time.RFC3339Nano, tc.instant)
				if err != nil || stored == nil || !stored.Equal(want) {
					t.Fatalf("stored %v, want %s, parse error %v", stored, tc.instant, err)
				}
			}
		})
	}
}

// Upgrade a legacy row, rather than just inspecting the migration's source.
func TestDeadlineMigrationPreservesLegacyNull(t *testing.T) {
	db := publicationDB(t)
	ctx := context.Background()
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "00009_lab_deadline.sql"))
	if err != nil {
		t.Fatalf("deadline migration missing: %v", err)
	}
	parts := strings.Split(string(migration), "-- +goose Down")
	if len(parts) != 2 {
		t.Fatal("migration requires Up and Down")
	}
	if _, err = db.Exec(ctx, parts[1]); err != nil {
		t.Fatal(err)
	}
	id := uuid.NewString()
	if _, err = db.Exec(ctx, `INSERT INTO labs(id,title) VALUES($1,'Pre-deadline legacy lab')`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(ctx, parts[0]); err != nil {
		t.Fatal(err)
	}
	var deadline *time.Time
	if err = db.QueryRow(ctx, `SELECT deadline FROM labs WHERE id=$1`, id).Scan(&deadline); err != nil || deadline != nil {
		t.Fatalf("legacy row must keep null deadline: %v, %v", deadline, err)
	}
}

func (f *deadlineFixture) publish(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	out := f.request("GET", "/labs/"+f.lab+"/publication", "")
	requireStatus(t, out, 200)
	var p publicationProgress
	if err := json.Unmarshal(out.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	return f.request("POST", "/labs/"+f.lab+"/publish", fmt.Sprintf(`{"reviewRevision":%d}`, p.Revision))
}

func (f *deadlineFixture) requireNoPublication(t *testing.T) {
	t.Helper()
	var publications, results int
	if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1),
 (SELECT count(*) FROM published_results WHERE lab_id=$1)`, f.lab).Scan(&publications, &results); err != nil {
		t.Fatal(err)
	}
	if publications != 0 || results != 0 {
		t.Fatalf("refusal must write no publication/results: %d/%d", publications, results)
	}
}

// Catches legacy/omitted deadlines silently authorizing publication.
func TestPublishRequiresDeadline(t *testing.T) {
	f := newDeadlineFixture(t)
	out := f.publish(t) // No findings/jobs: the review gate alone would allow it.
	requireStatus(t, out, 409)
	if !strings.Contains(out.Body.String(), "/deadline-required") {
		t.Fatal(out.Body.String())
	}
	f.requireNoPublication(t)
}

// Catches a missing/reversed gate, a strict-after bug at equality, and clock drift
// in the tests. The test commit adds only the clock seam, not its enforcement.
func TestPublishDeadlineBoundary(t *testing.T) {
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 123456000, time.UTC)
	for _, tc := range []struct {
		name   string
		now    time.Time
		status int
	}{
		{"before", deadline.Add(-time.Microsecond), 409},
		{"at", deadline, 200},
		{"after", deadline.Add(time.Microsecond), 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newDeadlineFixture(t)
			f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
			f.server.Now = func() time.Time { return tc.now }
			out := f.publish(t)
			requireStatus(t, out, tc.status)
			if tc.status == 409 {
				if !strings.Contains(out.Body.String(), "/deadline-not-reached") {
					t.Fatal(out.Body.String())
				}
				f.requireNoPublication(t)
			} else {
				var count int
				if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM lab_publications WHERE lab_id=$1 AND active`, f.lab).Scan(&count); err != nil || count != 1 {
					t.Fatalf("allowed publication not stored: count=%d, error=%v", count, err)
				}
			}
		})
	}
}

func TestPublishElapsedDeadlineRetainsReviewGate(t *testing.T) {
	f := newDeadlineFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
	student, submission, constraint := uuid.NewString(), uuid.NewString(), uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student')`, student, student+"@example.test")
	f.exec(t, `INSERT INTO submissions(id,lab_id,student_id,source,created_at) VALUES($1,$2,$3,$4,$5)`, submission, f.lab, student, []byte("int main() {}"), deadline.Add(-time.Hour))
	f.exec(t, `INSERT INTO jobs(id,submission_id,status) VALUES($1,$2,'completed')`, uuid.NewString(), submission)
	f.exec(t, `INSERT INTO judge_results(submission_id,verdict,detail) VALUES($1,'Accepted','OK')`, submission)
	f.exec(t, `INSERT INTO lab_constraints(id,lab_id,description,deduction) VALUES($1,$2,'Requirement',3)`, constraint, f.lab)
	f.exec(t, `INSERT INTO constraint_verdicts(submission_id,constraint_id,verdict,source) VALUES($1,$2,'unsure','model')`, submission, constraint)
	for _, now := range []time.Time{deadline, deadline.Add(time.Microsecond)} {
		f.server.Now = func() time.Time { return now }
		out := f.publish(t)
		requireStatus(t, out, 409)
		if !strings.Contains(out.Body.String(), "/pending-reviews") {
			t.Fatal(out.Body.String())
		}
		f.requireNoPublication(t)
	}
}
