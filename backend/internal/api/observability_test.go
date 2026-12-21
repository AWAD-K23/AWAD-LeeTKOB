package api

import (
	"context"
	"encoding/json"
	"leetkob/backend/internal/sandbox"
	"leetkob/backend/internal/semantic"
	"leetkob/backend/internal/worker"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Removing the read-only role/assignment guard must disclose neither metrics
// nor correlation records to students or another class's TA.
func TestObservabilityAccessAndPayloadBoundary(t *testing.T) {
	f := newAppealFixture(t)
	for _, path := range []string{"/observability", "/observability/labs/" + f.lab} {
		for _, user := range []string{"", f.student} {
			out := f.request(http.MethodGet, path, "", user)
			if out.Code != 401 && out.Code != 403 && out.Code != 404 {
				t.Fatalf("telemetry disclosed to %q: %d %s", user, out.Code, out.Body)
			}
		}
	}
	// A TA may open the selector page for their own labs, never another lab's data.
	if out := f.request(http.MethodGet, "/observability/labs/"+f.lab, "", f.otherTA); out.Code != 404 {
		t.Fatalf("unassigned TA telemetry: %d %s", out.Code, out.Body)
	}
	out := f.request(http.MethodGet, "/observability/labs/"+f.lab, "", f.ta)
	if out.Code != http.StatusOK {
		t.Fatalf("assigned TA dashboard: %d %s", out.Code, out.Body)
	}
	for _, field := range []string{"queueDepth", "oldestJobSeconds", "requestRate", "judgeDuration", "modelCalls", "unsureShare", "budget", "slo", "alerts", "spans"} {
		if !strings.Contains(out.Body.String(), `"`+field+`"`) {
			t.Fatalf("missing dashboard signal %s: %s", field, out.Body)
		}
	}
	for _, secret := range []string{"int main", "password_hash", "unused", "prompt", "sourceCode"} {
		if strings.Contains(out.Body.String(), secret) {
			t.Fatalf("telemetry exposes payload field %q", secret)
		}
	}
}

type telemetryRunner struct{}

func (telemetryRunner) Run(_ context.Context, _ []byte, _ string, mode string) (sandbox.Result, error) {
	if mode == "analyze" {
		return sandbox.Result{Verdict: "Executed", Output: "std::sort\t1"}, nil
	}
	return sandbox.Result{Verdict: "Executed", Output: "OK"}, nil
}

func TestSubmissionTelemetryCrossesQueueWithoutPayload(t *testing.T) {
	f := newAppealFixture(t)
	f.exec(`UPDATE labs SET deadline=NULL WHERE id=$1`, f.lab)
	f.exec(`INSERT INTO lab_tests(id,lab_id,input,expected_output) VALUES(gen_random_uuid(),$1,'private-input','OK')`, f.lab)
	// Preserve the existing fixture and submit a new attempt through real intake.
	loaded, err := f.server.Sessions.Load(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	f.server.Sessions.Put(loaded, "user_id", f.student)
	token, _, err := f.server.Sessions.Commit(loaded)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/labs/"+f.lab+"/submissions", strings.NewReader(`{"source":"secret-source-payload"}`))
	req.Header.Set("Origin", f.server.Origin)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "telemetry-test")
	req.AddCookie(&http.Cookie{Name: f.server.Sessions.Cookie.Name, Value: token})
	out := httptest.NewRecorder()
	f.server.Routes().ServeHTTP(out, req)
	if out.Code != 201 {
		t.Fatalf("intake %d %s", out.Code, out.Body)
	}
	var created struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(out.Body.Bytes(), &created) != nil {
		t.Fatal("bad response")
	}
	w := worker.Worker{DB: f.db, Runner: telemetryRunner{}, SemanticFor: func(lab, submission string) semantic.Checker {
		return (worker.ModelConfig{}).Checker(f.db, lab, submission)
	}}
	if found, err := w.ProcessOne(context.Background()); !found || err != nil {
		t.Fatalf("worker %v %v", found, err)
	}
	result := f.request("GET", "/observability/labs/"+f.lab, "", f.ta)
	if result.Code != 200 {
		t.Fatalf("dashboard %d %s", result.Code, result.Body)
	}
	for _, stage := range []string{"http.intake", "queue.wait.wall", "worker.process", "judge", "rules", "model.stage", "skipped_disabled", "result.store"} {
		if !strings.Contains(result.Body.String(), stage) {
			t.Fatalf("missing %s: %s", stage, result.Body)
		}
	}
	for _, payload := range []string{"secret-source-payload", "private-input", f.student + "@example.test", "password", "prompt", "response"} {
		if strings.Contains(result.Body.String(), payload) {
			t.Fatalf("payload exposed: %s", payload)
		}
	}
	var orphan int
	err = f.db.QueryRow(context.Background(), `SELECT count(*) FROM telemetry_spans c WHERE c.submission_id=$1
	AND c.parent_id<>'' AND NOT EXISTS(SELECT 1 FROM telemetry_spans p WHERE p.submission_id=c.submission_id AND p.span_id=c.parent_id)`, created.ID).Scan(&orphan)
	if err != nil || orphan != 0 {
		t.Fatalf("orphan spans %d %v", orphan, err)
	}
}

// The load test must report how many submissions reached the model. Counting
// provider spans in the newest-1000 span list undercounted (19 of 80 on 21 Dec),
// so the dashboard counts distinct submissions over all of the lab's provider calls.
func TestModelCallsCountDistinctSubmissionsBeyondSpanWindow(t *testing.T) {
	f := newAppealFixture(t)
	other := uuid.NewString() // spans carry no foreign key; a second id is enough
	// Three provider calls for two submissions, all older than 1,000 later spans.
	for i, submission := range []string{f.submission, f.submission, other} {
		f.exec(`INSERT INTO telemetry_spans(submission_id,lab_id,span_id,service,stage,outcome,started_at,duration_ms,model,usage_known,cost_micro_usd)
		VALUES($1,$2,$3,'worker','provider.call','ok',now()-interval '1 hour',800,'gemini-3.5-flash-lite',true,500)`,
			submission, f.lab, "provider-"+string(rune('a'+i)))
	}
	f.exec(`INSERT INTO telemetry_spans(lab_id,span_id,service,stage,outcome,started_at,duration_ms,status_code)
	SELECT $1,'poll-'||n,'api','http.request','ok',now(),1,200 FROM generate_series(1,1001) n`, f.lab)
	out := f.request("GET", "/observability/labs/"+f.lab, "", f.ta)
	if out.Code != 200 {
		t.Fatalf("dashboard %d %s", out.Code, out.Body)
	}
	var body struct {
		ModelCalls struct {
			Count       int `json:"count"`
			Submissions int `json:"submissions"`
		} `json:"modelCalls"`
		Spans []map[string]any `json:"spans"`
	}
	if err := json.Unmarshal(out.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, s := range body.Spans {
		if s["stage"] == "provider.call" {
			t.Fatalf("fixture must push provider spans out of the span window")
		}
	}
	if body.ModelCalls.Count != 3 || body.ModelCalls.Submissions != 2 {
		t.Fatalf("modelCalls count=%d submissions=%d, want 3 and 2", body.ModelCalls.Count, body.ModelCalls.Submissions)
	}
}

func TestSLOAlertPersistsTransitionsNotEveryPoll(t *testing.T) {
	f := newAppealFixture(t)
	f.exec(`UPDATE submissions SET created_at=now()-interval '61 seconds' WHERE id=$1`, f.submission)
	f.exec(`DELETE FROM judge_results WHERE submission_id=$1`, f.submission)
	path := "/observability/labs/" + f.lab
	for i := 0; i < 2; i++ {
		out := f.request("GET", path, "", f.ta)
		if out.Code != 200 || !strings.Contains(out.Body.String(), `"state":"FIRING"`) {
			t.Fatalf("SLO did not fire: %d %s", out.Code, out.Body)
		}
	}
	f.exec(`INSERT INTO judge_results(submission_id,verdict,detail,judged_at)
	SELECT id,'Accepted','test fixture only',created_at+interval '60 seconds' FROM submissions WHERE id=$1`, f.submission)
	out := f.request("GET", path, "", f.ta)
	if out.Code != 200 {
		t.Fatalf("SLO dashboard: %d %s", out.Code, out.Body)
	}
	var states []string
	rows, err := f.db.Query(context.Background(), "SELECT state FROM telemetry_alerts WHERE lab_id=$1 ORDER BY id", f.lab)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var state string
		if rows.Scan(&state) != nil {
			t.Fatal("scan")
		}
		states = append(states, state)
	}
	if strings.Join(states, ",") != "FIRING,RESOLVED" {
		t.Fatalf("alert transitions %v", states)
	}
}
