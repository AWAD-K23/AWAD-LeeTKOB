package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
)

type studentSubmissionFixture struct {
	*deadlineFixture
	student string
	cookie  *http.Cookie
}

func newStudentSubmissionFixture(t *testing.T) *studentSubmissionFixture {
	t.Helper()
	f := newDeadlineFixture(t)
	student := uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student')`, student, student+"@example.test")
	f.exec(t, `INSERT INTO enrollments(lab_id,student_id) VALUES($1,$2)`, f.lab, student)
	ctx, err := f.server.Sessions.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	f.server.Sessions.Put(ctx, "user_id", student)
	token, _, err := f.server.Sessions.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return &studentSubmissionFixture{
		deadlineFixture: f,
		student:         student,
		cookie:          &http.Cookie{Name: f.cookie.Name, Value: token},
	}
}

func (f *studentSubmissionFixture) submit(key, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/labs/"+f.lab+"/submissions", strings.NewReader(body))
	req.Header.Set("Origin", f.server.Origin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	req.AddCookie(f.cookie)
	out := httptest.NewRecorder()
	f.server.Routes().ServeHTTP(out, req)
	return out
}

func TestSubmissionDeadlineAdmission(t *testing.T) {
	f := newStudentSubmissionFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		receipt  time.Time
		expected int
		hasLimit bool
	}{
		{"one microsecond before", deadline.Add(-time.Microsecond), 201, true},
		{"exact cutoff", deadline, 409, true},
		{"one microsecond after", deadline.Add(time.Microsecond), 409, true},
		{"no deadline", deadline.Add(time.Hour), 201, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var limit any
			if tc.hasLimit {
				limit = deadline
			}
			f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, limit)
			var calls atomic.Int32
			f.server.Now = func() time.Time {
				calls.Add(1)
				return tc.receipt
			}
			var beforeSubmissions, beforeJobs, beforeKeys int
			if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT count(*) FROM idempotency_keys WHERE lab_id=$1)`, f.lab).Scan(&beforeSubmissions, &beforeJobs, &beforeKeys); err != nil {
				t.Fatal(err)
			}
			out := f.submit("admission-"+strings.ReplaceAll(tc.name, " ", "-"), `{"source":"int main() {}"}`)
			if out.Code != tc.expected {
				t.Fatalf("want HTTP %d, got %d: %s", tc.expected, out.Code, out.Body)
			}
			if calls.Load() != 1 {
				t.Fatalf("trusted receipt clock called %d times, want once", calls.Load())
			}
			var afterSubmissions, afterJobs, afterKeys int
			if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT count(*) FROM idempotency_keys WHERE lab_id=$1)`, f.lab).Scan(&afterSubmissions, &afterJobs, &afterKeys); err != nil {
				t.Fatal(err)
			}
			if tc.expected == 409 {
				if !strings.Contains(out.Body.String(), "/deadline-passed") {
					t.Fatalf("wrong late problem: %s", out.Body)
				}
				if beforeSubmissions != afterSubmissions || beforeJobs != afterJobs || beforeKeys != afterKeys {
					t.Fatalf("late request wrote data: before %d/%d/%d after %d/%d/%d",
						beforeSubmissions, beforeJobs, beforeKeys, afterSubmissions, afterJobs, afterKeys)
				}
				requireAdmissionDrain(t, f)
				return
			}
			var response submission
			if err := json.Unmarshal(out.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			var createdAt time.Time
			if err := f.db.QueryRow(context.Background(), `SELECT created_at FROM submissions WHERE id=$1`, response.ID).Scan(&createdAt); err != nil {
				t.Fatal(err)
			}
			if !createdAt.Equal(tc.receipt) {
				t.Fatalf("created_at %s does not equal trusted receipt %s", createdAt, tc.receipt)
			}
			if afterSubmissions != beforeSubmissions+1 || afterJobs != beforeJobs+1 || afterKeys != beforeKeys+1 {
				t.Fatalf("accepted request not atomic: before %d/%d/%d after %d/%d/%d",
					beforeSubmissions, beforeJobs, beforeKeys, afterSubmissions, afterJobs, afterKeys)
			}
			requireAdmissionDrain(t, f)
		})
	}
}

func TestSubmissionIdempotencyAfterDeadline(t *testing.T) {
	f := newStudentSubmissionFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
	var calls atomic.Int32
	f.server.Now = func() time.Time {
		calls.Add(1)
		return deadline.Add(-time.Second)
	}

	first := f.submit("replay-after-cutoff", `{"source":"int main() {}"}`)
	if first.Code != http.StatusCreated {
		t.Fatalf("initial submission: %d %s", first.Code, first.Body)
	}
	var beforeSubmissions, beforeJobs, beforeKeys int
	if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT count(*) FROM idempotency_keys WHERE lab_id=$1)`, f.lab).Scan(&beforeSubmissions, &beforeJobs, &beforeKeys); err != nil {
		t.Fatal(err)
	}
	f.server.Now = func() time.Time {
		calls.Add(1)
		return deadline
	}

	replay := f.submit("replay-after-cutoff", `{"source":"int main() {}"}`)
	if replay.Code != http.StatusCreated || replay.Header().Get("Idempotent-Replayed") != "true" ||
		replay.Body.String() != first.Body.String() {
		t.Fatalf("matching retry did not replay stored 201 body: %d %s", replay.Code, replay.Body)
	}
	mismatch := f.submit("replay-after-cutoff", `{"source":"int main() { return 1; }"}`)
	if mismatch.Code != http.StatusUnprocessableEntity || !strings.Contains(mismatch.Body.String(), "/idempotency-key-reused") {
		t.Fatalf("mismatched retry changed behavior: %d %s", mismatch.Code, mismatch.Body)
	}
	var afterSubmissions, afterJobs, afterKeys int
	if err := f.db.QueryRow(context.Background(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT count(*) FROM idempotency_keys WHERE lab_id=$1)`, f.lab).Scan(&afterSubmissions, &afterJobs, &afterKeys); err != nil {
		t.Fatal(err)
	}
	if beforeSubmissions != afterSubmissions || beforeJobs != afterJobs || beforeKeys != afterKeys {
		t.Fatalf("retry mutated rows: before %d/%d/%d after %d/%d/%d",
			beforeSubmissions, beforeJobs, beforeKeys, afterSubmissions, afterJobs, afterKeys)
	}
	requireAdmissionDrain(t, f)
}

func TestSubmissionFailureReleasesAdmissionBarrier(t *testing.T) {
	for _, tc := range []struct {
		name       string
		body       string
		jobFailure bool
		want       int
	}{
		{name: "malformed request", body: "{", want: http.StatusBadRequest},
		{name: "job insert rollback", body: `{"source":"int main() {}"}`, jobFailure: true, want: http.StatusServiceUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newStudentSubmissionFixture(t)
			deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
			f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
			var calls atomic.Int32
			f.server.Now = func() time.Time {
				if calls.Add(1) == 1 {
					return deadline.Add(-time.Second)
				}
				return deadline.Add(time.Second)
			}
			if tc.jobFailure {
				f.exec(t, `CREATE FUNCTION reject_test_job() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'forced job insertion failure'; END $$`)
				f.exec(t, `CREATE TRIGGER reject_test_job BEFORE INSERT ON jobs
FOR EACH ROW EXECUTE FUNCTION reject_test_job()`)
			}
			out := f.submit("failure-cleanup", tc.body)
			if out.Code != tc.want {
				t.Fatalf("want HTTP %d, got %d: %s", tc.want, out.Code, out.Body)
			}
			if tc.jobFailure {
				f.exec(t, `DROP TRIGGER reject_test_job ON jobs`)
				f.exec(t, `DROP FUNCTION reject_test_job()`)
			}
			var rows int
			if err := f.db.QueryRow(context.Background(), `SELECT count(*) FROM submissions WHERE lab_id=$1`, f.lab).Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if rows != 0 {
				t.Fatalf("failed admission left %d submission rows", rows)
			}
			published := f.request(http.MethodPost, "/labs/"+f.lab+"/publish", `{"reviewRevision":1}`)
			if published.Code != http.StatusOK {
				t.Fatalf("barrier was not released after failed request: %d %s", published.Code, published.Body)
			}
		})
	}
}

func requireAdmissionDrain(t *testing.T, f *studentSubmissionFixture) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := f.server.admissions.wait(ctx, f.lab); err != nil {
		t.Fatalf("submission handler leaked its readiness registration: %v", err)
	}
}
