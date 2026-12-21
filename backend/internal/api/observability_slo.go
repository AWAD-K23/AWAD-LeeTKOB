package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"leetkob/backend/internal/telemetry"
)

// evaluateLabSLO computes the lab's SLO (95% of submissions final within 60 s)
// and stores a row in telemetry_alerts only when the state changes. The lab row
// lock serializes the dashboard and the timer, so a transition is stored once.
func evaluateLabSLO(ctx context.Context, tx pgx.Tx, lab uuid.UUID) (eligible, breached int64, state string, changed bool, err error) {
	if _, err = tx.Exec(ctx, "SELECT id FROM labs WHERE id=$1 FOR UPDATE", lab); err != nil {
		return
	}
	err = tx.QueryRow(ctx, `SELECT count(*),count(*) FILTER(WHERE
	(r.submission_id IS NULL OR extract(epoch FROM r.judged_at-s.created_at)>60))
	FROM submissions s LEFT JOIN judge_results r ON r.submission_id=s.id
	WHERE s.lab_id=$1 AND (s.created_at<now()-interval '60 seconds' OR r.submission_id IS NOT NULL)`, lab).Scan(&eligible, &breached)
	if err != nil {
		return
	}
	state = "RESOLVED"
	if eligible > 0 && float64(breached)/float64(eligible) > .05 {
		state = "FIRING"
	}
	tag, err := tx.Exec(ctx, `INSERT INTO telemetry_alerts(lab_id,state,eligible,breached)
	SELECT $1,$2,$3,$4 WHERE COALESCE((SELECT state FROM telemetry_alerts WHERE lab_id=$1 ORDER BY id DESC LIMIT 1),'RESOLVED')<>$2`,
		lab, state, eligible, breached)
	changed = err == nil && tag.RowsAffected() == 1
	return
}

// EvaluateSLOs evaluates every lab that can still change state: labs with a
// submission in the last two hours or one that has no judge result yet.
func EvaluateSLOs(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `SELECT DISTINCT s.lab_id FROM submissions s
	LEFT JOIN judge_results r ON r.submission_id=s.id
	WHERE s.created_at>now()-interval '2 hours' OR r.submission_id IS NULL`)
	if err != nil {
		return err
	}
	labs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, lab := range labs {
		tx, err := db.Begin(ctx)
		if err != nil {
			return err
		}
		eligible, breached, state, changed, err := evaluateLabSLO(ctx, tx, lab)
		if err == nil {
			err = tx.Commit(ctx)
		}
		_ = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		if changed {
			telemetry.Alert(lab.String(), state, eligible, breached, time.Now())
		}
	}
	return nil
}

// StartSLOEvaluator runs EvaluateSLOs every interval until ctx ends, so the
// alert fires when the SLO breaks rather than when someone opens the dashboard.
func StartSLOEvaluator(ctx context.Context, db *pgxpool.Pool, interval time.Duration) {
	go func() {
		tick := time.NewTicker(interval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if err := EvaluateSLOs(ctx, db); err != nil && ctx.Err() == nil {
					// Never print the error text, which can carry connection settings.
					log.Print(`{"level":"error","service":"slo","stage":"slo.evaluate","outcome":"error"}`)
				}
			}
		}
	}()
}

// observabilityLogs serves every log line of one submission in an assigned lab,
// one JSON object per line, rebuilt from the stored spans the services logged.
func (s *Server) observabilityLogs(w http.ResponseWriter, r *http.Request) {
	_, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	submission, err := uuid.Parse(r.URL.Query().Get("submission"))
	if err != nil {
		fail(w, 400, "invalid-submission", "Invalid submission id", "Pass ?submission=<submission UUID>.")
		return
	}
	rows, err := s.DB.Query(r.Context(), `SELECT submission_id::text,lab_id::text,span_id,parent_id,service,stage,outcome,
	started_at,duration_ms,status_code,model,provider_id,input_tokens,output_tokens,cost_micro_usd,usage_known
	FROM telemetry_spans WHERE lab_id=$1 AND submission_id=$2 ORDER BY started_at,id LIMIT 5000`, lab, submission)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	var body []byte
	for rows.Next() {
		var e telemetry.Event
		if rows.Scan(&e.SubmissionID, &e.LabID, &e.SpanID, &e.ParentID, &e.Service, &e.Stage, &e.Outcome,
			&e.StartedAt, &e.DurationMS, &e.StatusCode, &e.Model, &e.ProviderID, &e.InputTokens, &e.OutputTokens,
			&e.CostMicroUSD, &e.UsageKnown) != nil {
			internal(w)
			return
		}
		e.StartedAt = e.StartedAt.UTC()
		body = append(append(body, telemetry.Line(e)...), '\n')
	}
	if rows.Err() != nil {
		internal(w)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}
