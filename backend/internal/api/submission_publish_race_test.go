package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPreCutoffReceiptPublishLockPolicyConflict(t *testing.T) {
	f := newStudentSubmissionFixture(t)
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)

	receiptCaptured := make(chan struct{})
	releaseReceipt := make(chan struct{})
	var calls atomic.Int32
	f.server.Now = func() time.Time {
		if calls.Add(1) == 1 {
			close(receiptCaptured)
			<-releaseReceipt
			return deadline.Add(-time.Microsecond)
		}
		return deadline.Add(time.Microsecond)
	}
	beforeRevision := int64(0)
	if err := f.db.QueryRow(t.Context(), `SELECT review_revision FROM labs WHERE id=$1`, f.lab).Scan(&beforeRevision); err != nil {
		t.Fatal(err)
	}
	submissionDone := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		submissionDone <- f.submit("publish-race", `{"source":"int main() {}"}`)
	}()
	<-receiptCaptured

	// Publish reaches and commits the same lab-row lock while the pre-cutoff
	// submission has already captured its trusted receipt but has not started
	// its transaction/admission. The empty lab is publishable immediately.
	status := f.request(http.MethodGet, "/labs/"+f.lab+"/publication", "")
	if status.Code != http.StatusOK {
		close(releaseReceipt)
		t.Fatalf("publication status: %d %s", status.Code, status.Body)
	}
	var progress publicationProgress
	if err := json.Unmarshal(status.Body.Bytes(), &progress); err != nil {
		close(releaseReceipt)
		t.Fatal(err)
	}
	published := f.request(http.MethodPost, "/labs/"+f.lab+"/publish",
		`{"reviewRevision":`+jsonNumber(progress.Revision)+`}`)
	if published.Code != http.StatusOK {
		close(releaseReceipt)
		t.Fatalf("Publish did not win/commit the lab lock: %d %s", published.Code, published.Body)
	}
	close(releaseReceipt)
	submitted := <-submissionDone

	var rows, jobs, revisionDelta, active, currentPublication, publishedResults int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT review_revision-$2 FROM labs WHERE id=$1),
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1 AND active),
 (SELECT count(*) FROM lab_publications p JOIN labs l ON l.id=p.lab_id
  WHERE p.lab_id=$1 AND p.active AND p.revision=l.review_revision),
 (SELECT count(*) FROM published_results WHERE lab_id=$1)`, f.lab, beforeRevision).
		Scan(&rows, &jobs, &revisionDelta, &active, &currentPublication, &publishedResults); err != nil {
		t.Fatal(err)
	}
	if submitted.Code != http.StatusCreated || rows != 1 || jobs != 1 || revisionDelta == 0 ||
		active != 1 || currentPublication != 0 || publishedResults != 0 {
		t.Fatalf("unexpected receipt/Publish ordering: HTTP %d, rows=%d, jobs=%d, revisionDelta=%d, activePublications=%d, currentPublications=%d, publishedResults=%d; body=%s",
			submitted.Code, rows, jobs, revisionDelta, active, currentPublication, publishedResults, submitted.Body)
	}

	late := f.submit("genuinely-late-after-publish", `{"source":"int main() { return 1; }"}`)
	var afterRows, afterJobs, afterDelta int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1),
 (SELECT review_revision-$2 FROM labs WHERE id=$1)`, f.lab, beforeRevision).
		Scan(&afterRows, &afterJobs, &afterDelta); err != nil {
		t.Fatal(err)
	}
	if late.Code != http.StatusConflict || afterRows != rows || afterJobs != jobs || afterDelta != revisionDelta {
		t.Fatalf("genuinely late request changed published-lab state: HTTP %d rows=%d jobs=%d revisionDelta=%d; body=%s",
			late.Code, afterRows, afterJobs, afterDelta, late.Body)
	}
}
