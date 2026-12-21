package api

import (
	"bufio"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// Graders must find every log line for one submission by its id without SSH,
// and without the dashboard's newest-1000 span window hiding older lines.
func TestSubmissionLogsReturnEveryLineBeyondSpanWindow(t *testing.T) {
	f := newAppealFixture(t)
	for i, stage := range []string{"http.intake", "judge", "provider.call"} {
		f.exec(`INSERT INTO telemetry_spans(submission_id,lab_id,span_id,service,stage,outcome,started_at,duration_ms,model,usage_known,cost_micro_usd)
		VALUES($1,$2,$3,'worker',$4,'ok',now()-interval '1 hour'+$5*interval '1 second',800,'gemini-3.5-flash-lite',true,500)`,
			f.submission, f.lab, "line-"+string(rune('a'+i)), stage, i)
	}
	f.exec(`INSERT INTO telemetry_spans(submission_id,lab_id,span_id,service,stage,outcome,started_at,duration_ms)
	SELECT $1,$2,'other-'||n,'api','http.request','ok',now(),1 FROM generate_series(1,1001) n`, uuid.NewString(), f.lab)
	path := "/observability/labs/" + f.lab + "/logs?submission=" + f.submission

	out := f.request("GET", path, "", f.ta)
	if out.Code != 200 {
		t.Fatalf("logs %d %s", out.Code, out.Body)
	}
	var stages []string
	scan := bufio.NewScanner(strings.NewReader(out.Body.String()))
	for scan.Scan() {
		var line map[string]any
		if err := json.Unmarshal(scan.Bytes(), &line); err != nil {
			t.Fatalf("log line is not JSON: %q", scan.Text())
		}
		for _, key := range []string{"level", "time", "service", "stage", "submissionId"} {
			if _, ok := line[key]; !ok {
				t.Fatalf("log line lacks %s: %q", key, scan.Text())
			}
		}
		if line["submissionId"] != f.submission {
			t.Fatalf("line for another submission: %q", scan.Text())
		}
		stages = append(stages, line["stage"].(string))
	}
	if strings.Join(stages, ",") != "http.intake,judge,provider.call" {
		t.Fatalf("stages %v, want all three in time order", stages)
	}

	for _, user := range []string{"", f.student} {
		if out := f.request("GET", path, "", user); out.Code != 401 && out.Code != 403 {
			t.Fatalf("logs disclosed to %q: %d", user, out.Code)
		}
	}
	if out := f.request("GET", path, "", f.otherTA); out.Code != 404 {
		t.Fatalf("unassigned TA logs: %d %s", out.Code, out.Body)
	}
	if out := f.request("GET", "/observability/labs/"+f.lab+"/logs?submission=not-a-uuid", "", f.ta); out.Code != 400 {
		t.Fatalf("bad id: %d %s", out.Code, out.Body)
	}
}

// The SLO alert must fire on a timer, not only while someone has the dashboard open.
func TestSLOEvaluatorFiresWithoutDashboard(t *testing.T) {
	f := newAppealFixture(t)
	f.exec(`UPDATE submissions SET created_at=now()-interval '61 seconds' WHERE id=$1`, f.submission)
	f.exec(`DELETE FROM judge_results WHERE submission_id=$1`, f.submission)
	for i := 0; i < 2; i++ {
		if err := EvaluateSLOs(context.Background(), f.db); err != nil {
			t.Fatal(err)
		}
	}
	var states []string
	rows, err := f.db.Query(context.Background(), "SELECT state FROM telemetry_alerts WHERE lab_id=$1 ORDER BY id", f.lab)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var s string
		if rows.Scan(&s) != nil {
			t.Fatal("scan")
		}
		states = append(states, s)
	}
	if strings.Join(states, ",") != "FIRING" {
		t.Fatalf("alert transitions %v, want one FIRING from the evaluator alone", states)
	}
}
