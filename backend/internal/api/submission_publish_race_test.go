package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
)

type blockingSessionStore struct {
	scs.CtxStore
	blocked atomic.Bool
	calls   atomic.Int32
	entered chan struct{}
	release chan struct{}
}

func (s *blockingSessionStore) FindCtx(ctx context.Context, token string) ([]byte, bool, error) {
	if s.calls.Add(1) == 1 {
		s.blocked.Store(true)
		close(s.entered)
		<-s.release
		s.blocked.Store(false)
	}
	return s.CtxStore.FindCtx(ctx, token)
}

func TestPublishWaitsForRequestBeforeSessionMiddleware(t *testing.T) {
	f := newStudentSubmissionFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)
	store := &blockingSessionStore{
		CtxStore: f.server.Sessions.Store.(scs.CtxStore),
		entered:  make(chan struct{}),
		release:  make(chan struct{}),
	}
	f.server.Sessions.Store = store
	f.server.Now = func() time.Time {
		if store.blocked.Load() {
			return deadline.Add(time.Second)
		}
		return deadline.Add(-time.Microsecond)
	}

	submissionDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		submissionDone <- f.submit("session-middleware-race", `{"source":"int main() {}"}`)
	}()
	<-store.entered
	waitCtx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	err := f.server.admissions.wait(waitCtx, f.lab)
	cancel()
	if err != context.DeadlineExceeded {
		close(store.release)
		<-submissionDone
		t.Fatalf("request held in session middleware was not registered before receipt processing: wait returned %v", err)
	}

	publishDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		publishDone <- f.request(http.MethodPost, "/labs/"+f.lab+"/publish", `{"reviewRevision":1}`)
	}()
	select {
	case published := <-publishDone:
		close(store.release)
		<-submissionDone
		t.Fatalf("Publish returned %d while an on-time request was in session middleware: %s",
			published.Code, published.Body)
	case <-time.After(2 * time.Second):
	}
	close(store.release)
	submitted := <-submissionDone
	if submitted.Code != http.StatusCreated {
		t.Fatalf("on-time submission: %d %s", submitted.Code, submitted.Body)
	}
	published := <-publishDone
	if published.Code == http.StatusOK {
		t.Fatalf("Publish committed before the request's submission/job rows: %s", published.Body)
	}
	var rows, publications int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1 AND active)`, f.lab).
		Scan(&rows, &publications); err != nil {
		t.Fatal(err)
	}
	if rows != 1 || publications != 0 {
		t.Fatalf("middleware race state: rows=%d active publications=%d", rows, publications)
	}
}

func TestPublishWaitsForOnTimeAdmissionAndIncludesSubmission(t *testing.T) {
	f := newStudentSubmissionFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)

	receiptCaptured := make(chan struct{})
	releaseReceipt := make(chan struct{})
	publishDone := make(chan *httptest.ResponseRecorder, 1)
	var calls atomic.Int32
	f.server.Now = func() time.Time {
		if calls.Add(1) == 1 {
			close(receiptCaptured)
			<-releaseReceipt
			return deadline.Add(-time.Microsecond)
		}
		return deadline.Add(time.Second)
	}
	submissionDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		submissionDone <- f.submit("publish-race", `{"source":"int main() {}"}`)
	}()
	<-receiptCaptured

	go func() {
		publishDone <- f.request(http.MethodPost, "/labs/"+f.lab+"/publish", `{"reviewRevision":1}`)
	}()
	var published *httptest.ResponseRecorder
	select {
	case published = <-publishDone:
		close(releaseReceipt)
		<-submissionDone
		if published.Code == http.StatusOK {
			t.Fatalf("Publish committed while the pre-cutoff submission was in flight: %s", published.Body)
		}
		t.Fatalf("expected Publish to wait at the admission barrier, got early response %d: %s", published.Code, published.Body)
	case <-time.After(2 * time.Second):
		// The submit handler is deliberately blocked in the injected trusted
		// clock. Publish must not return until this on-time request is recorded.
	}
	close(releaseReceipt)
	submitted := <-submissionDone
	if submitted.Code != http.StatusCreated {
		t.Fatalf("on-time submission: %d %s", submitted.Code, submitted.Body)
	}
	published = <-publishDone
	if published.Code == http.StatusOK {
		t.Fatalf("Publish committed before judging the admitted submission: %s", published.Body)
	}

	var publications, jobs int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1 AND active),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1 AND j.status <> 'completed')`,
		f.lab).Scan(&publications, &jobs); err != nil {
		t.Fatal(err)
	}
	if publications != 0 || jobs != 1 {
		t.Fatalf("in-flight Publish left incomplete publication: active publications=%d pending jobs=%d", publications, jobs)
	}

	var created submission
	if err := json.Unmarshal(submitted.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	submission := created.ID
	f.exec(t, `UPDATE jobs SET status='completed' WHERE submission_id=$1`, submission)
	f.exec(t, `INSERT INTO judge_results(submission_id,verdict,detail) VALUES($1,'Accepted','test result')`, submission)
	constraint := uuid.NewString()
	f.exec(t, `INSERT INTO lab_constraints(id,lab_id,description,deduction) VALUES($1,$2,'Review after admission',2)`, constraint, f.lab)
	f.exec(t, `INSERT INTO constraint_verdicts(submission_id,constraint_id,verdict,source,reason)
VALUES($1,$2,'violation','model','test evidence')`, submission, constraint)

	status := f.request(http.MethodGet, "/labs/"+f.lab+"/publication", "")
	if status.Code != http.StatusOK {
		t.Fatalf("publication status after judging: %d %s", status.Code, status.Body)
	}
	var progress publicationProgress
	if err := json.Unmarshal(status.Body.Bytes(), &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Incomplete != 0 || progress.Pending != 1 {
		t.Fatalf("completed Accepted attempt should wait for its required TA review: %+v", progress)
	}
	published = f.request(http.MethodPost, "/labs/"+f.lab+"/publish",
		`{"reviewRevision":`+jsonNumber(progress.Revision)+`}`)
	if published.Code != http.StatusConflict {
		t.Fatalf("Publish passed with a required review pending: %d %s", published.Code, published.Body)
	}
	reviewPath := "/labs/" + f.lab + "/submissions/" + submission + "/constraints/" + constraint + "/review"
	review := f.request(http.MethodPost, reviewPath,
		`{"decision":"violation","evidence":[{"line":1,"text":"int main() {}"}]}`)
	if review.Code != http.StatusOK {
		t.Fatalf("TA review after admitted submission: %d %s", review.Code, review.Body)
	}
	status = f.request(http.MethodGet, "/labs/"+f.lab+"/publication", "")
	if status.Code != http.StatusOK {
		t.Fatalf("publication status after TA review: %d %s", status.Code, status.Body)
	}
	if err := json.Unmarshal(status.Body.Bytes(), &progress); err != nil {
		t.Fatal(err)
	}
	if progress.Incomplete != 0 || progress.Pending != 0 {
		t.Fatalf("completed judging/review should be publishable: %+v", progress)
	}
	published = f.request(http.MethodPost, "/labs/"+f.lab+"/publish",
		`{"reviewRevision":`+jsonNumber(progress.Revision)+`}`)
	if published.Code != http.StatusOK {
		t.Fatalf("subsequent Publish: %d %s", published.Code, published.Body)
	}
	var publishedID string
	if err := f.db.QueryRow(t.Context(), `SELECT submission_id::text FROM published_results WHERE lab_id=$1`, f.lab).Scan(&publishedID); err != nil {
		t.Fatal(err)
	}
	if publishedID != submission {
		t.Fatalf("subsequent Publish included %s, want admitted on-time submission %s", publishedID, submission)
	}
	replay := f.submit("publish-race", `{"source":"int main() {}"}`)
	if replay.Code != http.StatusCreated || replay.Header().Get("Idempotent-Replayed") != "true" ||
		replay.Body.String() != submitted.Body.String() {
		t.Fatalf("post-Publish matching retry changed the admitted result: %d %s", replay.Code, replay.Body)
	}
	mismatch := f.submit("publish-race", `{"source":"int main() { return 1; }"}`)
	if mismatch.Code != http.StatusUnprocessableEntity {
		t.Fatalf("post-Publish mismatched retry changed behavior: %d %s", mismatch.Code, mismatch.Body)
	}
	late := f.submit("new-late-key", `{"source":"int main() { return 2; }"}`)
	if late.Code != http.StatusConflict {
		t.Fatalf("new post-cutoff request was not rejected: %d %s", late.Code, late.Body)
	}
	var submissions, pendingJobs, currentPublications, results int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1 AND j.status <> 'completed'),
 (SELECT count(*) FROM lab_publications p JOIN labs l ON l.id=p.lab_id
  WHERE p.lab_id=$1 AND p.active AND p.revision=l.review_revision),
 (SELECT count(*) FROM published_results WHERE lab_id=$1)`, f.lab).
		Scan(&submissions, &pendingJobs, &currentPublications, &results); err != nil {
		t.Fatal(err)
	}
	if submissions != 1 || pendingJobs != 0 || currentPublications != 1 || results != 1 {
		t.Fatalf("retry/late calls changed published state: submissions=%d pendingJobs=%d currentPublications=%d results=%d",
			submissions, pendingJobs, currentPublications, results)
	}
}
