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

func TestCountedSubmissionsAreLatestEligible(t *testing.T) {
	f := newDeadlineFixture(t)
	student := uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student')`, student, student+"@example.test")
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)

	olderAccepted := "00000000-0000-4000-8000-000000000001"
	newerWrongAnswer := "00000000-0000-4000-8000-000000000002"
	tieWinner := "00000000-0000-4000-8000-000000000003"
	lateAccepted := "00000000-0000-4000-8000-000000000004"
	records := []struct {
		id, source, verdict string
		at                  time.Time
	}{
		{olderAccepted, "older", "Accepted", deadline.Add(-time.Hour)},
		{newerWrongAnswer, "newer-wa", "Wrong Answer", deadline.Add(-time.Minute)},
		{tieWinner, "tie-winner", "Wrong Answer", deadline.Add(-time.Minute)},
		{lateAccepted, "late", "Accepted", deadline.Add(time.Second)},
	}
	for _, row := range records {
		f.exec(t, `INSERT INTO submissions(id,lab_id,student_id,source,created_at) VALUES($1,$2,$3,$4,$5)`,
			row.id, f.lab, student, []byte(row.source), row.at)
	}

	var got string
	err := f.db.QueryRow(context.Background(), `SELECT id::text FROM (`+countedSubmissions+`) counted`, f.lab).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}
	if got != tieWinner {
		t.Fatalf("counted submission %s, want latest pre-deadline submission %s (not older Accepted or later late row)", got, tieWinner)
	}
}

func TestReviewPublishAndStudentMarksUseLatestEligible(t *testing.T) {
	f := newDeadlineFixture(t)
	student := uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student')`, student, student+"@example.test")
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
	olderAccepted := uuid.NewString()
	newerWrongAnswer := uuid.NewString()
	lateAccepted := uuid.NewString()
	for _, row := range []struct {
		id, verdict string
		at          time.Time
	}{
		{olderAccepted, "Accepted", deadline.Add(-time.Hour)},
		{newerWrongAnswer, "Wrong Answer", deadline.Add(-time.Minute)},
		{lateAccepted, "Accepted", deadline.Add(time.Second)},
	} {
		f.exec(t, `INSERT INTO submissions(id,lab_id,student_id,source,created_at) VALUES($1,$2,$3,'int main() {}',$4)`, row.id, f.lab, student, row.at)
		f.exec(t, `INSERT INTO jobs(id,submission_id,status) VALUES($1,$2,'completed')`, uuid.NewString(), row.id)
		f.exec(t, `INSERT INTO judge_results(submission_id,verdict,detail) VALUES($1,$2,'test')`, row.id, row.verdict)
	}
	f.server.Now = func() time.Time { return deadline.Add(time.Hour) }

	queue := f.request(http.MethodGet, "/labs/"+f.lab+"/review-queue", "")
	if queue.Code != http.StatusOK || strings.TrimSpace(queue.Body.String()) != "[]" {
		t.Fatalf("queue contains a non-counted Accepted attempt: %d %s", queue.Code, queue.Body)
	}
	earlier := f.request(http.MethodGet, "/labs/"+f.lab+"/earlier-submissions", "")
	if earlier.Code != http.StatusOK {
		t.Fatalf("earlier submissions: %d %s", earlier.Code, earlier.Body)
	}
	var earlierRows []map[string]any
	if err := json.Unmarshal(earlier.Body.Bytes(), &earlierRows); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, row := range earlierRows {
		seen[row["submissionId"].(string)] = true
	}
	if len(seen) != 2 || !seen[olderAccepted] || !seen[lateAccepted] {
		t.Fatalf("non-counted attempts not shown as read-only earlier submissions: %v", seen)
	}

	status := f.request(http.MethodGet, "/labs/"+f.lab+"/publication", "")
	if status.Code != http.StatusOK {
		t.Fatalf("publication status: %d %s", status.Code, status.Body)
	}
	var progress publicationProgress
	if err := json.Unmarshal(status.Body.Bytes(), &progress); err != nil {
		t.Fatal(err)
	}
	publish := f.request(http.MethodPost, "/labs/"+f.lab+"/publish", `{"reviewRevision":`+jsonNumber(progress.Revision)+`}`)
	if publish.Code != http.StatusOK {
		t.Fatalf("publish: %d %s", publish.Code, publish.Body)
	}
	var publishedID string
	if err := f.db.QueryRow(context.Background(), `SELECT submission_id::text FROM published_results WHERE lab_id=$1`, f.lab).Scan(&publishedID); err != nil {
		t.Fatal(err)
	}
	if publishedID != newerWrongAnswer {
		t.Fatalf("published %s, want latest eligible Wrong Answer %s", publishedID, newerWrongAnswer)
	}

	ctx, err := f.server.Sessions.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	f.server.Sessions.Put(ctx, "user_id", student)
	token, _, err := f.server.Sessions.Commit(ctx)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/submissions/"+newerWrongAnswer+"/published-result", nil)
	req.AddCookie(&http.Cookie{Name: f.cookie.Name, Value: token})
	out := httptest.NewRecorder()
	f.server.Routes().ServeHTTP(out, req)
	if out.Code != http.StatusOK || !strings.Contains(out.Body.String(), newerWrongAnswer) {
		t.Fatalf("counted student's published mark unavailable: %d %s", out.Code, out.Body)
	}
	for _, id := range []string{olderAccepted, lateAccepted} {
		req = httptest.NewRequest(http.MethodGet, "/submissions/"+id+"/published-result", nil)
		req.AddCookie(&http.Cookie{Name: f.cookie.Name, Value: token})
		out = httptest.NewRecorder()
		f.server.Routes().ServeHTTP(out, req)
		if out.Code != http.StatusNotFound {
			t.Fatalf("non-counted result %s visible: %d %s", id, out.Code, out.Body)
		}
	}
}

func jsonNumber(n int64) string {
	return fmt.Sprintf("%d", n)
}
