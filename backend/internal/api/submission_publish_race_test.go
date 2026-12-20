package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

)

func TestPreCutoffReceiptCannotMutateAfterPublishWinsLabLock(t *testing.T) {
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

	var rows, revisionDelta, active int
	if err := f.db.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM submissions WHERE lab_id=$1),
 (SELECT review_revision-$2 FROM labs WHERE id=$1),
 (SELECT count(*) FROM lab_publications WHERE lab_id=$1 AND active)`, f.lab, beforeRevision).Scan(&rows, &revisionDelta, &active); err != nil {
		t.Fatal(err)
	}
	if submitted.Code != http.StatusConflict || rows != 0 || revisionDelta != 0 || active != 1 ||
		!strings.Contains(submitted.Body.String(), "deadline-passed") {
		t.Fatalf("pre-cutoff receipt admitted after Publish committed: HTTP %d, rows=%d, revisionDelta=%d, activePublications=%d; body=%s",
			submitted.Code, rows, revisionDelta, active, submitted.Body)
	}
}
