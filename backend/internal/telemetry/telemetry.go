// Package telemetry deliberately accepts no free-form attributes or payloads.
// Durations within a process use an unmodified time.Now monotonic reading.
package telemetry

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Event struct {
	SubmissionID string    `json:"submissionId,omitempty"`
	LabID        string    `json:"labId,omitempty"`
	SpanID       string    `json:"spanId"`
	ParentID     string    `json:"parentId,omitempty"`
	Service      string    `json:"service"`
	Stage        string    `json:"stage"`
	Outcome      string    `json:"outcome"`
	StartedAt    time.Time `json:"time"`
	DurationMS   float64   `json:"durationMs"`
	StatusCode   int       `json:"statusCode,omitempty"`
	Model        string    `json:"model,omitempty"`
	ProviderID   string    `json:"providerRequestId,omitempty"`
	InputTokens  int64     `json:"inputTokens,omitempty"`
	OutputTokens int64     `json:"outputTokens,omitempty"`
	CostMicroUSD int64     `json:"costMicroUsd"`
	UsageKnown   bool      `json:"usageKnown"`
	Level        string    `json:"level"`
}

type Scope struct {
	DB                      *pgxpool.Pool
	Submission, Lab, Parent string
}
type key struct{}

func With(ctx context.Context, s *Scope) context.Context { return context.WithValue(ctx, key{}, s) }
func Get(ctx context.Context) *Scope                     { s, _ := ctx.Value(key{}).(*Scope); return s }

var logger = log.New(os.Stderr, "", 0)

// Line renders an event as the one structured JSON log line it is written as,
// so stored spans can be served back as exactly the lines the services logged.
func Line(e Event) []byte {
	e.Level = "info"
	if e.Outcome == "error" || e.StatusCode >= 500 {
		e.Level = "error"
	}
	if e.DurationMS < 0 {
		e.DurationMS = 0
	}
	data, _ := json.Marshal(e)
	return data
}

// Alert logs one SLO state transition; the transition itself is stored in
// telemetry_alerts by the caller, so its time matches this line.
func Alert(lab, state string, eligible, breached int64, at time.Time) {
	level := "info"
	if state == "FIRING" {
		level = "warn"
	}
	data, _ := json.Marshal(struct {
		Level    string    `json:"level"`
		Time     time.Time `json:"time"`
		Service  string    `json:"service"`
		Stage    string    `json:"stage"`
		Outcome  string    `json:"outcome"`
		LabID    string    `json:"labId"`
		Eligible int64     `json:"eligible"`
		Breached int64     `json:"breached"`
		Rule     string    `json:"rule"`
	}{level, at.UTC(), "slo", "slo.alert", state, lab, eligible, breached, "95% of submissions final within 60 seconds"})
	logger.Print(string(data))
}

func Record(db *pgxpool.Pool, e Event) {
	if e.DurationMS < 0 {
		e.DurationMS = 0 // the stored span must satisfy duration_ms>=0 too
	}
	data := Line(e)
	logger.Print(string(data))
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := db.Exec(ctx, `INSERT INTO telemetry_spans
	(submission_id,lab_id,span_id,parent_id,service,stage,outcome,started_at,duration_ms,status_code,
	model,provider_id,input_tokens,output_tokens,cost_micro_usd,usage_known)
	VALUES(NULLIF($1,'')::uuid,NULLIF($2,'')::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		e.SubmissionID, e.LabID, e.SpanID, e.ParentID, e.Service, e.Stage, e.Outcome, e.StartedAt, e.DurationMS, e.StatusCode,
		e.Model, e.ProviderID, e.InputTokens, e.OutputTokens, e.CostMicroUSD, e.UsageKnown)
	if err != nil {
		// Do not print DB errors, which can contain values or connection settings.
		logger.Print(`{"level":"error","service":"telemetry","stage":"persist","outcome":"error"}`)
	}
}

// Start returns a child context and a bounded, payload-free completion callback.
func Start(ctx context.Context, service, stage string) (context.Context, func(string)) {
	s := Get(ctx)
	if s == nil {
		return ctx, func(string) {}
	}
	start := time.Now()
	id := uuid.NewString()
	child := *s
	child.Parent = id
	var once sync.Once
	return With(ctx, &child), func(outcome string) {
		once.Do(func() {
			Record(s.DB, Event{SubmissionID: s.Submission, LabID: s.Lab, SpanID: id, ParentID: s.Parent,
				Service: service, Stage: stage, Outcome: outcome, StartedAt: start.UTC(),
				DurationMS: float64(time.Since(start).Microseconds()) / 1000})
		})
	}
}
