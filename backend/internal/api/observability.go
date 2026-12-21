package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"leetkob/backend/internal/telemetry"
)

type telemetryWriter struct {
	http.ResponseWriter
	status int
}

func (w *telemetryWriter) WriteHeader(n int) {
	if w.status == 0 {
		w.status = n
		w.ResponseWriter.WriteHeader(n)
	}
}
func (w *telemetryWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}

func (s *Server) observeHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		scope := &telemetry.Scope{DB: s.DB, Parent: uuid.NewString()}
		r = r.WithContext(telemetry.With(r.Context(), scope))
		wrapped := &telemetryWriter{ResponseWriter: w}
		next.ServeHTTP(wrapped, r)
		if wrapped.status == 0 {
			wrapped.status = 200
		}
		stage := "http.request"
		// Never log the raw URL, query, headers, body, session or idempotency key.
		if scope.Submission != "" && r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/submissions") {
			stage = "http.intake"
		}
		telemetry.Record(s.DB, telemetry.Event{SubmissionID: scope.Submission, LabID: scope.Lab,
			SpanID: scope.Parent, Service: "api", Stage: stage, Outcome: httpOutcome(wrapped.status),
			StartedAt: start.UTC(), DurationMS: float64(time.Since(start).Microseconds()) / 1000,
			StatusCode: wrapped.status})
	})
}
func httpOutcome(status int) string {
	if status >= 400 {
		return "error"
	}
	return "ok"
}

func (s *Server) observabilityPage(w http.ResponseWriter, r *http.Request) {
	id, role, ok := s.identity(w, r)
	if !ok {
		return
	}
	if role != "ta" && role != "admin" {
		fail(w, 403, "forbidden", "Forbidden", "Telemetry requires a TA or administrator.")
		return
	}
	rows, err := s.DB.Query(r.Context(), `SELECT id::text FROM labs l WHERE $2='admin' OR EXISTS
	(SELECT 1 FROM class_tas t WHERE t.class_id=l.class_id AND t.ta_id=$1) ORDER BY id`, id, role)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) != nil {
			internal(w)
			return
		}
		ids = append(ids, id)
	}
	if rows.Err() != nil {
		internal(w)
		return
	}
	options := ""
	for _, id := range ids {
		options += `<option>` + id + `</option>`
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(strings.ReplaceAll(observabilityHTML, "{{OPTIONS}}", options)))
}

func (s *Server) observabilityLabs(w http.ResponseWriter, r *http.Request) {
	id, role, ok := s.identity(w, r)
	if !ok {
		return
	}
	if role != "ta" && role != "admin" {
		fail(w, 403, "forbidden", "Forbidden", "Telemetry requires a TA or administrator.")
		return
	}
	rows, err := s.DB.Query(r.Context(), `SELECT l.id::text, l.title FROM labs l WHERE $2='admin' OR EXISTS
		(SELECT 1 FROM class_tas t WHERE t.class_id=l.class_id AND t.ta_id=$1)
		ORDER BY l.title, l.id`, id, role)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	out := []map[string]string{}
	for rows.Next() {
		var labID, title string
		if rows.Scan(&labID, &title) != nil {
			internal(w)
			return
		}
		out = append(out, map[string]string{"id": labID, "title": title})
	}
	if rows.Err() != nil {
		internal(w)
		return
	}
	jsonResponse(w, out)
}

func (s *Server) observabilityData(w http.ResponseWriter, r *http.Request) {
	id, role, ok := s.identity(w, r)
	if !ok {
		return
	}
	if role != "ta" && role != "admin" {
		fail(w, 403, "forbidden", "Forbidden", "Telemetry requires a TA or administrator.")
		return
	}
	lab, err := uuid.Parse(chi.URLParam(r, "labId"))
	if err != nil {
		fail(w, 404, "not-found", "Lab not found", "The lab was not found.")
		return
	}
	var allowed bool
	if err := s.DB.QueryRow(r.Context(), `SELECT EXISTS(
		SELECT 1 FROM labs l WHERE l.id=$1 AND ($3='admin' OR EXISTS(
			SELECT 1 FROM class_tas t WHERE t.class_id=l.class_id AND t.ta_id=$2)))`, lab, id, role).Scan(&allowed); err != nil {
		internal(w)
		return
	}
	if !allowed {
		fail(w, 404, "not-found", "Lab not found", "The lab was not found.")
		return
	}
	// Polling the scoped dashboard evaluates and persists the SLO alert.
	// Operators run the included monitor to evaluate even with no browser open.
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT id FROM labs WHERE id=$1 FOR UPDATE", lab); err != nil {
		internal(w)
		return
	}
	var eligible, breached int64
	err = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE
	(r.submission_id IS NULL OR extract(epoch FROM r.judged_at-s.created_at)>60))
	FROM submissions s LEFT JOIN judge_results r ON r.submission_id=s.id
	WHERE s.lab_id=$1 AND (s.created_at<now()-interval '60 seconds' OR r.submission_id IS NOT NULL)`, lab).Scan(&eligible, &breached)
	if err != nil {
		internal(w)
		return
	}
	state := "RESOLVED"
	if eligible > 0 && float64(breached)/float64(eligible) > .05 {
		state = "FIRING"
	}
	if _, err = tx.Exec(ctx, `INSERT INTO telemetry_alerts(lab_id,state,eligible,breached)
	SELECT $1,$2,$3,$4 WHERE COALESCE((SELECT state FROM telemetry_alerts WHERE lab_id=$1 ORDER BY id DESC LIMIT 1),'RESOLVED')<>$2`,
		lab, state, eligible, breached); err != nil {
		internal(w)
		return
	}
	var raw []byte
	err = tx.QueryRow(ctx, `SELECT json_build_object(
	'labId',($1::uuid)::text,
	'queueDepth',(SELECT count(*) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1 AND j.status IN ('pending','processing')),
	'oldestJobSeconds',(SELECT coalesce(max(extract(epoch FROM now()-j.created_at)),0) FROM jobs j JOIN submissions s ON s.id=j.submission_id WHERE s.lab_id=$1 AND j.status IN ('pending','processing')),
	'requestRate',json_build_object('windowSeconds',300,'requestsPerSecond',(SELECT count(*)/300.0 FROM telemetry_spans WHERE service='api' AND (lab_id=$1 OR lab_id IS NULL) AND started_at>now()-interval '5 minutes'),
	'errors',(SELECT count(*) FROM telemetry_spans WHERE service='api' AND (lab_id=$1 OR lab_id IS NULL) AND status_code>=400 AND started_at>now()-interval '5 minutes'),
	'errors5xx',(SELECT count(*) FROM telemetry_spans WHERE service='api' AND (lab_id=$1 OR lab_id IS NULL) AND status_code>=500 AND started_at>now()-interval '5 minutes'),
	'scope','lab HTTP plus anonymous/global HTTP counts; no URLs or identities'),
	'judgeDuration',(SELECT json_build_object('count',count(*),'p50Ms',percentile_cont(.5) WITHIN GROUP(ORDER BY duration_ms),'p95Ms',percentile_cont(.95) WITHIN GROUP(ORDER BY duration_ms)) FROM telemetry_spans WHERE lab_id=$1 AND stage='judge'),
	'modelCalls',(SELECT json_build_object('count',count(*),'errors',count(*) FILTER(WHERE outcome<>'ok'),'timeouts',count(*) FILTER(WHERE outcome='timeout'),
	'latencyP95Ms',percentile_cont(.95) WITHIN GROUP(ORDER BY duration_ms),'inputTokens',coalesce(sum(input_tokens),0),'outputTokens',coalesce(sum(output_tokens),0),
	'costMicroUsd',coalesce(sum(cost_micro_usd),0),'unknownUsage',count(*) FILTER(WHERE NOT usage_known))
	FROM telemetry_spans WHERE lab_id=$1 AND stage='provider.call'),
	'unsureShare',(SELECT coalesce(avg((v.verdict='unsure')::int),0) FROM constraint_verdicts v JOIN submissions s ON s.id=v.submission_id WHERE s.lab_id=$1),
	'budget',(SELECT json_build_object('capMicroUsd',(SELECT cap_micro_usd FROM telemetry_budgets WHERE lab_id=$1),
	'modelEnabled',(SELECT model_enabled FROM telemetry_budgets WHERE lab_id=$1),'reservedOrChargedMicroUsd',coalesce(sum(charged_micro_usd),0),
	'unknownUsageReservations',count(*) FILTER(WHERE status='reserved')) FROM model_calls WHERE lab_id=$1),
	'slo',json_build_object('target','95% final within 60s','window','all submissions in this lab; unfinished eligible after 60s','eligible',$2::bigint,'breached',$3::bigint,'state',$4::text),
	'alerts',coalesce((SELECT json_agg(a ORDER BY a.id) FROM (SELECT id,observed_at,state,eligible,breached,rule FROM telemetry_alerts WHERE lab_id=$1 ORDER BY id DESC LIMIT 100)a),'[]'::json),
	'spans',coalesce((SELECT json_agg(t ORDER BY t.started_at,t.id) FROM (SELECT id,submission_id,span_id,parent_id,service,stage,outcome,started_at,duration_ms,status_code,model,provider_id,input_tokens,output_tokens,cost_micro_usd,usage_known FROM telemetry_spans WHERE lab_id=$1 ORDER BY id DESC LIMIT 1000)t),'[]'::json))`,
		lab, eligible, breached, state).Scan(&raw)
	if err != nil {
		internal(w)
		return
	}
	if tx.Commit(ctx) != nil {
		internal(w)
		return
	}
	var out any
	if json.Unmarshal(raw, &out) != nil {
		internal(w)
		return
	}
	jsonResponse(w, out)
}

// Keep the trace UI outside React so no extra frontend dependencies are needed.
// textContent (never innerHTML) renders all dynamic data.
const observabilityHTML = `<!doctype html><meta charset="utf-8"><title>LeeTKOB observability</title>
<style>body{font:16px system-ui;background:#10212d;color:#eef6fc;margin:30px}select,input,button{font:inherit;padding:10px}pre{white-space:pre-wrap;background:#1b3445;padding:16px}table{width:100%;border-collapse:collapse}td,th{padding:8px;border:1px solid #456;text-align:left}.bar{background:#5ba;width:var(--w);height:8px}</style>
<h1>LeeTKOB — scoped observability</h1>
<p>Local telemetry, not proof of public availability or real-provider verification. SLO: 95% finalized within 60s. C4's 15-minute bound is separate.</p>
<label>Lab <select id="lab">{{OPTIONS}}</select></label>
<label>Submission correlation ID <input id="filter" size="40" placeholder="all in lab"></label><button id="refresh">Refresh</button>
<p id="status" role="status"></p><h2>Dashboard</h2><pre id="metrics"></pre><h2>SLO alert history</h2><pre id="alerts"></pre>
<h2>Correlated spans — payload-free</h2><p>Submission ID is the durable trace ID. Parent/span IDs cross the queue; process durations are monotonic. Queue age/wait use database wall time and are explicitly not monotonic spans.</p>
<table><thead><tr><th>Submission</th><th>Service / stage</th><th>Outcome</th><th>Start UTC</th><th>ms</th><th>Span / parent</th><th>Model / usage</th></tr></thead><tbody id="spans"></tbody></table>
<script>
const el=id=>document.getElementById(id);
async function refresh(){try{
const r=await fetch('/api/observability/labs/'+encodeURIComponent(el('lab').value));
if(!r.ok)throw Error('HTTP '+r.status);
const d=await r.json();const {spans,alerts,...metrics}=d;
el('metrics').textContent=JSON.stringify(metrics,null,2);el('alerts').textContent=JSON.stringify(alerts,null,2);
el('spans').replaceChildren();
for(const s of spans.filter(s=>!el('filter').value||s.submission_id===el('filter').value)){
const row=document.createElement('tr');
for(const value of [s.submission_id,s.service+' / '+s.stage,s.outcome,s.started_at,Number(s.duration_ms).toFixed(2),s.span_id+' / '+s.parent_id,s.model+' '+JSON.stringify({requestId:s.provider_id,input:s.input_tokens,output:s.output_tokens,costMicroUsd:s.cost_micro_usd,usageKnown:s.usage_known})]){const td=document.createElement('td');td.textContent=value??'';row.append(td)}el('spans').append(row)}
el('status').textContent='Observed '+new Date().toISOString()+' — '+d.slo.state;
}catch(e){el('status').textContent=e.message}}
el('refresh').onclick=refresh;el('lab').onchange=refresh;el('filter').oninput=refresh;refresh();setInterval(refresh,5000);
</script>`
