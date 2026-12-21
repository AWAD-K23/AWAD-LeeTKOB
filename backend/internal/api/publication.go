package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const countedSubmissions = `SELECT DISTINCT ON (s.student_id) s.id FROM submissions s
 JOIN labs l ON l.id=s.lab_id
 WHERE s.lab_id=$1 AND (l.deadline IS NULL OR s.created_at < l.deadline)
 ORDER BY s.student_id,s.created_at DESC,s.id DESC`

// Partial Fisher-Yates: uniform sampling without replacement, with an injectable
// source for reproducible tests. Production uses the OS random source.
func samplePasses(n int, random func(int) (int, error)) ([]int, error) {
	indices := make([]int, n)
	for i := range indices {
		indices[i] = i
	}
	k := (n + 9) / 10
	for i := 0; i < k; i++ {
		j, err := random(n - i)
		if err != nil {
			return nil, err
		}
		if j < 0 || j >= n-i {
			return nil, errors.New("invalid random index")
		}
		indices[i], indices[i+j] = indices[i+j], indices[i]
	}
	return indices[:k], nil
}

// All readers/writers of review state lock the lab first. Population mutations
// take this same lock in migration 00008, including worker and direct SQL writes.
func (s *Server) reviewPopulation(ctx context.Context, lab uuid.UUID) (pgx.Tx, int64, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, 0, err
	}
	var revision int64
	if err = tx.QueryRow(ctx, `SELECT review_revision FROM labs WHERE id=$1 FOR UPDATE`, lab).Scan(&revision); err != nil {
		tx.Rollback(ctx)
		return nil, 0, err
	}
	if err = s.ensureSample(ctx, tx, lab, revision); err != nil {
		tx.Rollback(ctx)
		return nil, 0, err
	}
	return tx, revision, nil
}

func (s *Server) ensureSample(ctx context.Context, tx pgx.Tx, lab uuid.UUID, revision int64) error {
	result, err := tx.Exec(ctx, `INSERT INTO review_populations(lab_id,revision) VALUES($1,$2) ON CONFLICT DO NOTHING`, lab, revision)
	if err != nil || result.RowsAffected() == 0 {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT v.submission_id::text,v.constraint_id::text
 FROM constraint_verdicts v JOIN submissions s ON s.id=v.submission_id
 JOIN judge_results j ON j.submission_id=s.id AND j.verdict='Accepted'
 JOIN lab_constraints c ON c.id=v.constraint_id AND c.lab_id=s.lab_id
 WHERE s.id IN (`+countedSubmissions+`) AND v.verdict='pass'
 ORDER BY v.submission_id,v.constraint_id`, lab)
	if err != nil {
		return err
	}
	var passes [][2]string
	for rows.Next() {
		var pair [2]string
		if err = rows.Scan(&pair[0], &pair[1]); err != nil {
			rows.Close()
			return err
		}
		passes = append(passes, pair)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	random := s.ReviewRandom
	if random == nil {
		random = func(n int) (int, error) {
			v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
			if err != nil {
				return 0, err
			}
			return int(v.Int64()), nil
		}
	}
	selected, err := samplePasses(len(passes), random)
	if err != nil {
		return err
	}
	for _, i := range selected {
		if _, err = tx.Exec(ctx, `INSERT INTO review_pass_samples(lab_id,revision,submission_id,constraint_id) VALUES($1,$2,$3,$4)`, lab, revision, passes[i][0], passes[i][1]); err != nil {
			return err
		}
	}
	return nil
}

type publicationProgress struct {
	Revision            int64      `json:"reviewRevision"`
	Required            int        `json:"required"`
	Reviewed            int        `json:"reviewed"`
	Pending             int        `json:"pending"`
	Incomplete          int        `json:"incompleteSubmissions"`
	Published           bool       `json:"published"`
	Deadline            *time.Time `json:"deadline"`
	DeadlineReached     bool       `json:"deadlineReached"`
	CanSetDeadline      bool       `json:"canSetDeadline"`
	CanPublish          bool       `json:"canPublish"`
	PreviouslyPublished bool       `json:"previouslyPublished"`
}

func (s *Server) progress(ctx context.Context, tx pgx.Tx, lab uuid.UUID, revision int64) (publicationProgress, error) {
	p := publicationProgress{Revision: revision}
	err := tx.QueryRow(ctx, `SELECT count(*),count(r.submission_id)
 FROM constraint_verdicts v JOIN submissions s ON s.id=v.submission_id
 JOIN judge_results j ON j.submission_id=s.id AND j.verdict='Accepted'
 JOIN lab_constraints c ON c.id=v.constraint_id AND c.lab_id=s.lab_id
 LEFT JOIN review_pass_samples sample ON sample.lab_id=$1 AND sample.revision=$2
 AND sample.submission_id=s.id AND sample.constraint_id=c.id
 LEFT JOIN constraint_reviews r ON r.submission_id=s.id AND r.constraint_id=c.id
 AND r.review_revision=$2 AND r.applied_deduction=CASE WHEN r.decision='violation' THEN c.deduction ELSE 0 END
 WHERE s.id IN (`+countedSubmissions+`) AND (v.verdict IN ('violation','unsure') OR sample.submission_id IS NOT NULL)`, lab, revision).Scan(&p.Required, &p.Reviewed)
	if err != nil {
		return p, err
	}
	p.Pending = p.Required - p.Reviewed
	err = tx.QueryRow(ctx, `SELECT count(*) FROM submissions s
 LEFT JOIN jobs job ON job.submission_id=s.id LEFT JOIN judge_results j ON j.submission_id=s.id
 WHERE s.id IN (`+countedSubmissions+`) AND (job.status IS DISTINCT FROM 'completed' OR j.submission_id IS NULL
 OR (j.verdict='Accepted' AND EXISTS(SELECT 1 FROM lab_constraints c WHERE c.lab_id=$1
 AND NOT EXISTS(SELECT 1 FROM constraint_verdicts v WHERE v.submission_id=s.id AND v.constraint_id=c.id))))`, lab).Scan(&p.Incomplete)
	if err != nil {
		return p, err
	}
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM lab_publications WHERE lab_id=$1 AND revision=$2 AND active)`, lab, revision).Scan(&p.Published)
	if err != nil {
		return p, err
	}
	var everPublished bool
	if err = tx.QueryRow(ctx, `SELECT deadline,EXISTS(SELECT 1 FROM lab_publications WHERE lab_id=$1) FROM labs WHERE id=$1`, lab).Scan(&p.Deadline, &everPublished); err != nil {
		return p, err
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	p.DeadlineReached = p.Deadline != nil && !now().Before(*p.Deadline)
	p.CanSetDeadline = p.Deadline == nil && !everPublished
	p.PreviouslyPublished = everPublished
	p.CanPublish = p.DeadlineReached && p.Pending == 0 && p.Incomplete == 0 && !p.Published
	return p, nil
}

func (s *Server) publicationStatus(w http.ResponseWriter, r *http.Request) {
	_, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	tx, revision, err := s.reviewPopulation(r.Context(), lab)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(r.Context())
	p, err := s.progress(r.Context(), tx, lab, revision)
	if err != nil {
		internal(w)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		internal(w)
		return
	}
	jsonResponse(w, p)
}

func (s *Server) publish(w http.ResponseWriter, r *http.Request) {
	id, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	if !s.validOrigin(r) {
		fail(w, 403, "invalid-origin", "Invalid origin", "The request origin is not allowed.")
		return
	}
	var in struct {
		Revision int64 `json:"reviewRevision"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF || in.Revision < 1 {
		fail(w, 400, "invalid-request", "Invalid request", "Provide the review revision.")
		return
	}
	// Drain submission handlers already in flight in this API process before
	// locking and checking the population. The database progress guards below
	// still require all resulting judging and TA review work to be complete.
	if err := s.admissions.wait(r.Context(), lab.String()); err != nil {
		if r.Context().Err() == nil {
			internal(w)
		}
		return
	}
	tx, revision, err := s.reviewPopulation(r.Context(), lab)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(r.Context())
	if in.Revision != revision {
		fail(w, 409, "stale-review-population", "Review population changed", "Reload and review the current population.")
		return
	}
	// reviewPopulation holds the lab row lock until this transaction completes.
	var deadline *time.Time
	if err = tx.QueryRow(r.Context(), `SELECT deadline FROM labs WHERE id=$1`, lab).Scan(&deadline); err != nil {
		internal(w)
		return
	}
	if deadline == nil {
		fail(w, 409, "deadline-required", "Deadline required", "Set a lab deadline before publishing.")
		return
	}
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	// Read the server clock after the lock; equality means the deadline elapsed.
	if now().Before(*deadline) {
		fail(w, 409, "deadline-not-reached", "Deadline not reached", "Wait until the lab deadline before publishing.")
		return
	}
	p, err := s.progress(r.Context(), tx, lab, revision)
	if err != nil {
		internal(w)
		return
	}
	if p.Published {
		if err = tx.Commit(r.Context()); err != nil {
			internal(w)
			return
		}
		jsonResponse(w, p)
		return
	}
	if p.Pending > 0 || p.Incomplete > 0 {
		fail(w, 409, "pending-reviews", "Reviews pending", "Complete judging and all required TA reviews before publishing.")
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO lab_publications(lab_id,revision,published_by) VALUES($1,$2,$3)
 ON CONFLICT(lab_id,revision) DO UPDATE SET active=true,published_by=excluded.published_by,published_at=now()`, lab, revision, id)
	if err != nil {
		internal(w)
		return
	}
	_, err = tx.Exec(r.Context(), `INSERT INTO published_results(lab_id,revision,submission_id,deduction)
 SELECT $1,$2,s.id,COALESCE((SELECT sum(c.deduction) FROM constraint_reviews r
 JOIN lab_constraints c ON c.id=r.constraint_id AND c.lab_id=$1
 WHERE r.submission_id=s.id AND r.review_revision=$2 AND r.decision='violation'
 AND r.applied_deduction=c.deduction),0)
 FROM submissions s WHERE s.id IN (`+countedSubmissions+`)
 ON CONFLICT(lab_id,revision,submission_id) DO UPDATE SET deduction=excluded.deduction`, lab, revision)
	if err != nil {
		internal(w)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		internal(w)
		return
	}
	p.Published = true
	jsonResponse(w, p)
}

func (s *Server) publishedResult(w http.ResponseWriter, r *http.Request) {
	id, role, ok := s.identity(w, r)
	if !ok {
		return
	}
	submission, err := uuid.Parse(chi.URLParam(r, "submissionId"))
	if err != nil {
		fail(w, 404, "not-found", "Result not found", "The published result was not found.")
		return
	}
	var revision int64
	var deduction float64
	var publishedAt time.Time
	var publishedBy string
	err = s.DB.QueryRow(r.Context(), `SELECT p.revision,p.deduction::float8,pub.published_at,pub.published_by::text
 FROM published_results p JOIN lab_publications pub ON pub.lab_id=p.lab_id AND pub.revision=p.revision AND pub.active
 JOIN labs l ON l.id=p.lab_id AND l.review_revision=p.revision
 JOIN submissions s ON s.id=p.submission_id
 WHERE s.id=$1 AND (($3='student' AND s.student_id=$2) OR ($3='ta' AND EXISTS
 (SELECT 1 FROM class_tas t WHERE t.class_id=l.class_id AND t.ta_id=$2)))`,
		submission, id, role).Scan(&revision, &deduction, &publishedAt, &publishedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not-found", "Result not found", "The published result was not found.")
		return
	}
	if err != nil {
		internal(w)
		return
	}
	ctx := r.Context()
	var currentMark float64
	err = s.DB.QueryRow(ctx, `SELECT COALESCE(
		(SELECT new_mark::float8 FROM mark_adjustments
		 WHERE submission_id=$1 AND revision=$2 ORDER BY created_at DESC,id DESC LIMIT 1),
		GREATEST(0,10-$3))`, submission, revision, deduction).Scan(&currentMark)
	if err != nil {
		internal(w)
		return
	}
	type deductionResult struct {
		ConstraintID   string  `json:"constraintId"`
		Constraint     string  `json:"constraint"`
		Amount         float64 `json:"amount"`
		AppealID       string  `json:"appealId,omitempty"`
		AppealStatus   string  `json:"appealStatus,omitempty"`
		Explanation    string  `json:"explanation,omitempty"`
		DecisionReason string  `json:"decisionReason,omitempty"`
		DecidedBy      string  `json:"decidedBy,omitempty"`
		DecidedAt      string  `json:"decidedAt,omitempty"`
		CanAppeal      bool    `json:"canAppeal"`
	}
	rows, err := s.DB.Query(ctx, `SELECT c.id::text,c.description,cr.applied_deduction::float8,
		COALESCE(a.id::text,''),COALESCE(a.status,''),COALESCE(a.explanation,''),
		COALESCE(a.decision_reason,''),COALESCE(a.decided_by::text,''),COALESCE(a.decided_at::text,'')
		FROM constraint_reviews cr
		JOIN lab_constraints c ON c.id=cr.constraint_id
		LEFT JOIN appeals a ON a.lab_id=c.lab_id AND a.revision=cr.review_revision
			AND a.submission_id=cr.submission_id AND a.constraint_id=c.id
		WHERE cr.submission_id=$1 AND cr.review_revision=$2 AND cr.decision='violation'
			AND cr.applied_deduction>0
		ORDER BY c.id`, submission, revision)
	if err != nil {
		internal(w)
		return
	}
	deductions := []deductionResult{}
	for rows.Next() {
		var item deductionResult
		if err = rows.Scan(&item.ConstraintID, &item.Constraint, &item.Amount, &item.AppealID,
			&item.AppealStatus, &item.Explanation, &item.DecisionReason, &item.DecidedBy, &item.DecidedAt); err != nil {
			rows.Close()
			internal(w)
			return
		}
		now := appealNow(s)
		item.CanAppeal = role == "student" && item.AppealID == "" &&
			!publishedAt.After(now) && !now.After(publishedAt.Add(appealWindow))
		deductions = append(deductions, item)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		internal(w)
		return
	}
	rows.Close()
	historyRows, err := s.DB.Query(ctx, `SELECT kind,COALESCE(appeal_id::text,''),actor_id::text,reason,
		previous_mark::float8,new_mark::float8,created_at::text
		FROM mark_adjustments WHERE submission_id=$1 AND revision=$2 ORDER BY created_at,id`, submission, revision)
	if err != nil {
		internal(w)
		return
	}
	history := []map[string]any{}
	for historyRows.Next() {
		var kind, appealID, actor, reason, createdAt string
		var previousMark, newMark float64
		if err = historyRows.Scan(&kind, &appealID, &actor, &reason, &previousMark, &newMark, &createdAt); err != nil {
			historyRows.Close()
			internal(w)
			return
		}
		history = append(history, map[string]any{
			"type": kind, "appealId": appealID, "actorId": actor, "reason": reason,
			"previousMark": previousMark, "newMark": newMark, "createdAt": createdAt,
		})
	}
	if err = historyRows.Err(); err != nil {
		historyRows.Close()
		internal(w)
		return
	}
	historyRows.Close()
	jsonResponse(w, map[string]any{
		"submissionId": submission.String(), "reviewRevision": revision,
		"deduction": deduction, "originalDeduction": deduction,
		"mark": currentMark, "originalMark": math.Max(0, 10-deduction),
		"deductions": deductions, "markHistory": history,
		"publishedAt": publishedAt.UTC().Format(time.RFC3339Nano), "publishedBy": publishedBy,
	})
}
