package worker

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"leetkob/backend/internal/semantic"
	"leetkob/backend/internal/telemetry"
)

// ModelConfig is worker-only configuration, never supplied to the sandbox.
type ModelConfig struct {
	Enabled        bool
	Name           string
	Key            string
	BudgetMicroUSD int64
}

// Checker binds a call to its lab budget without putting IDs in the prompt.
func (config ModelConfig) Checker(db *pgxpool.Pool, lab, submission string) semantic.Checker {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = db.Exec(ctx, `INSERT INTO telemetry_budgets(lab_id,cap_micro_usd,model_enabled) VALUES($1,$2,$3)
	ON CONFLICT(lab_id) DO UPDATE SET cap_micro_usd=excluded.cap_micro_usd,model_enabled=excluded.model_enabled,observed_at=clock_timestamp()`,
		lab, config.BudgetMicroUSD, config.Enabled)
	return semantic.Checker{
		Enabled: config.Enabled,
		Model: &budgetedModel{
			db: db, config: config, lab: lab, submission: submission,
		},
	}
}

type budgetedModel struct {
	db              *pgxpool.Pool
	config          ModelConfig
	lab, submission string
	// Tests inject an offline provider behind the actual persistent budget gate.
	newModel func(func(semantic.CallLog) error) (semantic.Model, error)
}

func (m *budgetedModel) Generate(ctx context.Context, request semantic.Request) ([]byte, error) {
	// Validate the provider configuration before reserving any budget.
	callID := uuid.NewString()
	factory := m.newModel
	if factory == nil {
		factory = func(record func(semantic.CallLog) error) (semantic.Model, error) {
			return semantic.NewGemini(m.config.Name, m.config.Key, record)
		}
	}
	model, err := factory(func(entry semantic.CallLog) error {
		stage := "provider.call"
		outcome := "ok"
		if entry.Outcome != "response_received" {
			outcome = "error"
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || entry.Outcome == "request_timeout" {
			outcome = "timeout"
		}
		if entry.Outcome == "cancelled_before_request" || entry.Outcome == "input_too_large" {
			stage = "provider.skipped"
			outcome = entry.Outcome
		}
		parent := ""
		if scope := telemetry.Get(ctx); scope != nil {
			parent = scope.Parent
		}
		telemetry.Record(m.db, telemetry.Event{SubmissionID: m.submission, LabID: m.lab, SpanID: callID, ParentID: parent,
			Service: "provider", Stage: stage, Outcome: outcome, StartedAt: entry.StartedAt, DurationMS: float64(entry.DurationMS),
			Model: entry.Model, ProviderID: entry.ProviderID, InputTokens: entry.InputTokens,
			OutputTokens: entry.OutputTokens + entry.ThinkingTokens, CostMicroUSD: entry.CostMicroUSD, UsageKnown: entry.UsageKnown})
		// Persist usage audit without code, prompt, evidence, response or test data.
		entry.Prompt = semantic.Request{}
		entry.Response = nil
		// Audit writes need their own short deadline after a provider timeout.
		auditCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return recordCall(auditCtx, m.db, callID, entry)
	})
	if err != nil {
		return nil, err
	}

	if err := reserveCall(ctx, m.db, callID, m.lab, m.submission, m.config.BudgetMicroUSD); err != nil {
		_, finish := telemetry.Start(ctx, "provider", "provider.skipped")
		if errors.Is(err, semantic.ErrBudgetExceeded) {
			finish("budget_exhausted")
		} else {
			finish("error")
		}
		return nil, err
	}

	return model.Generate(ctx, request)
}

// Lock the lab row before summing reservations. All workers use this lock, so
// simultaneous submissions cannot both spend the same remaining budget.
func reserveCall(
	ctx context.Context,
	db *pgxpool.Pool,
	id, lab, submission string,
	budget int64,
) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var locked string
	if err := tx.QueryRow(ctx, "SELECT id::text FROM labs WHERE id=$1 FOR UPDATE", lab).Scan(&locked); err != nil {
		return err
	}

	var charged int64
	if err := tx.QueryRow(ctx,
		"SELECT COALESCE(sum(charged_micro_usd),0)::bigint FROM model_calls WHERE lab_id=$1", lab,
	).Scan(&charged); err != nil {
		return err
	}

	if budget < semantic.ReserveMicroUSD || charged > budget-semantic.ReserveMicroUSD {
		return semantic.ErrBudgetExceeded
	}

	_, err = tx.Exec(ctx, `INSERT INTO model_calls
 (id,lab_id,submission_id,charged_micro_usd) VALUES($1,$2,$3,$4)`,
		id, lab, submission, semantic.ReserveMicroUSD,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// Unknown usage keeps the full reservation, including failed requests and
// crashed workers. Audit failure also leaves the reservation untouched.
func recordCall(ctx context.Context, db *pgxpool.Pool, id string, entry semantic.CallLog) error {
	charged := semantic.ReserveMicroUSD
	if entry.UsageKnown {
		charged = entry.CostMicroUSD
	}

	data, err := json.Marshal(struct {
		ProviderID   string    `json:"providerRequestId"`
		Model        string    `json:"model"`
		StartedAt    time.Time `json:"startedAt"`
		DurationMS   int64     `json:"durationMs"`
		InputTokens  int64     `json:"inputTokens"`
		OutputTokens int64     `json:"outputTokens"`
		CostMicroUSD int64     `json:"costMicroUsd"`
		UsageKnown   bool      `json:"usageKnown"`
		Outcome      string    `json:"outcome"`
	}{entry.ProviderID, entry.Model, entry.StartedAt, entry.DurationMS, entry.InputTokens,
		entry.OutputTokens + entry.ThinkingTokens, entry.CostMicroUSD, entry.UsageKnown, entry.Outcome})
	if err != nil {
		return err
	}

	tag, err := db.Exec(ctx, `UPDATE model_calls
 SET charged_micro_usd=$2,status='recorded',call_log=$3
 WHERE id=$1 AND status='reserved'`, id, charged, data)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("model audit reservation missing or already recorded")
	}

	return nil
}
