package api

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const appealWindow = 7 * 24 * time.Hour

func appealNow(s *Server) time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func jsonResponseStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		return
	}
}

func validExplanation(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) == 0 || len(value) > 5000 || !strings.ContainsAny(value, ".!?。！？") {
		return false
	}
	return containsLetterOrDigit(value)
}

func validDecisionReason(value string) bool {
	value = strings.TrimSpace(value)
	return len(value) > 0 && len(value) <= 5000 && containsLetterOrDigit(value)
}

func containsLetterOrDigit(value string) bool {
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func (s *Server) createAppeal(w http.ResponseWriter, r *http.Request) {
	student, role, ok := s.identity(w, r)
	if !ok {
		return
	}
	if role != "student" {
		fail(w, 403, "forbidden", "Forbidden", "Only the owning student may appeal a published deduction.")
		return
	}
	if !s.validOrigin(r) {
		fail(w, 403, "invalid-origin", "Invalid origin", "The request origin is not allowed.")
		return
	}
	submission, submissionErr := uuid.Parse(chi.URLParam(r, "submissionId"))
	constraint, constraintErr := uuid.Parse(chi.URLParam(r, "constraintId"))
	if submissionErr != nil || constraintErr != nil {
		fail(w, 404, "not-found", "Deduction not found", "The published deduction was not found.")
		return
	}
	var in struct {
		Explanation string `json:"explanation"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF || !validExplanation(in.Explanation) {
		fail(w, 400, "invalid-request", "Explanation required", "Explain in at least one sentence why you did not violate this constraint.")
		return
	}

	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(ctx)
	var lab string
	var revision int64
	var publishedAt time.Time
	var deduction float64
	err = tx.QueryRow(ctx, `
		SELECT p.lab_id::text,p.revision,pub.published_at,c.deduction::float8
		FROM published_results p
		JOIN lab_publications pub ON pub.lab_id=p.lab_id AND pub.revision=p.revision AND pub.active
		JOIN labs l ON l.id=p.lab_id AND l.review_revision=p.revision
		JOIN submissions s ON s.id=p.submission_id AND s.student_id=$2
		JOIN constraint_reviews cr ON cr.submission_id=s.id AND cr.constraint_id=$3
			AND cr.review_revision=p.revision AND cr.decision='violation' AND cr.applied_deduction>0
		JOIN lab_constraints c ON c.id=cr.constraint_id AND c.lab_id=p.lab_id
		WHERE p.submission_id=$1`, submission, student, constraint).Scan(&lab, &revision, &publishedAt, &deduction)
	if errors.Is(err, pgx.ErrNoRows) {
		var owns bool
		if lookupErr := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM submissions WHERE id=$1 AND student_id=$2)`, submission, student).Scan(&owns); lookupErr != nil {
			internal(w)
			return
		}
		if owns {
			fail(w, 409, "appeal-not-available", "Appeal unavailable", "Only a currently published constraint deduction can be appealed.")
		} else {
			fail(w, 404, "not-found", "Deduction not found", "The published deduction was not found.")
		}
		return
	}
	if err != nil {
		internal(w)
		return
	}
	if appealNow(s).After(publishedAt.Add(appealWindow)) {
		fail(w, 409, "appeal-window-closed", "Appeal window closed", "Appeals must be submitted within seven days of publication.")
		return
	}
	if publishedAt.After(appealNow(s)) {
		fail(w, 409, "appeal-not-available", "Appeal unavailable", "The publication timestamp is in the future.")
		return
	}
	id := uuid.New()
	result, err := tx.Exec(ctx, `INSERT INTO appeals(id,lab_id,revision,submission_id,constraint_id,student_id,explanation)
		VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT(lab_id,revision,submission_id,constraint_id) DO NOTHING`,
		id, lab, revision, submission, constraint, student, strings.TrimSpace(in.Explanation))
	if err != nil {
		internal(w)
		return
	}
	if result.RowsAffected() == 0 {
		fail(w, 409, "appeal-already-filed", "Appeal already filed", "Each published deduction may be appealed only once.")
		return
	}
	if err = tx.Commit(ctx); err != nil {
		internal(w)
		return
	}
	jsonResponseStatus(w, http.StatusCreated, map[string]any{
		"id": id.String(), "submissionId": submission.String(), "constraintId": constraint.String(),
		"explanation": strings.TrimSpace(in.Explanation), "status": "pending",
	})
}

func (s *Server) appealQueue(w http.ResponseWriter, r *http.Request) {
	_, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	rows, err := s.DB.Query(r.Context(), `
		SELECT a.id::text,a.submission_id::text,a.student_id::text,a.constraint_id::text,
			c.description,cr.applied_deduction::float8,a.explanation,a.status,a.submitted_at::text,
			COALESCE(a.decided_by::text,''),COALESCE(a.decision_reason,''),COALESCE(a.decided_at::text,'')
		FROM appeals a
		JOIN labs l ON l.id=a.lab_id AND l.review_revision=a.revision
		JOIN lab_publications p ON p.lab_id=a.lab_id AND p.revision=a.revision AND p.active
		JOIN constraint_reviews cr ON cr.submission_id=a.submission_id
			AND cr.constraint_id=a.constraint_id AND cr.review_revision=a.revision
		JOIN lab_constraints c ON c.id=a.constraint_id AND c.lab_id=a.lab_id
		WHERE a.lab_id=$1
		ORDER BY (a.status='pending') DESC,a.submitted_at,a.id`, lab)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, submission, student, constraint, description, explanation, status, submitted, actor, reason, decided string
		var amount float64
		if err = rows.Scan(&id, &submission, &student, &constraint, &description, &amount,
			&explanation, &status, &submitted, &actor, &reason, &decided); err != nil {
			internal(w)
			return
		}
		out = append(out, map[string]any{
			"id": id, "submissionId": submission, "studentId": student, "constraintId": constraint,
			"constraint": description, "deduction": amount, "explanation": explanation,
			"status": status, "submittedAt": submitted, "decidedBy": actor,
			"decisionReason": reason, "decidedAt": decided,
		})
	}
	if rows.Err() != nil {
		internal(w)
		return
	}
	jsonResponse(w, out)
}

func (s *Server) decideAppeal(w http.ResponseWriter, r *http.Request) {
	actor, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	if !s.validOrigin(r) {
		fail(w, 403, "invalid-origin", "Invalid origin", "The request origin is not allowed.")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "appealId"))
	if err != nil {
		fail(w, 404, "not-found", "Appeal not found", "The appeal was not found.")
		return
	}
	var in struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF ||
		(in.Decision != "accepted" && in.Decision != "rejected") || !validDecisionReason(in.Reason) {
		fail(w, 400, "invalid-request", "Decision reason required", "Choose accepted or rejected and provide a reason.")
		return
	}
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(ctx)
	var submission string
	var revision int64
	var status string
	var baseDeduction, appealedDeduction float64
	err = tx.QueryRow(ctx, `
		SELECT a.submission_id::text,a.revision,a.status,p.deduction::float8,cr.applied_deduction::float8
		FROM appeals a
		JOIN published_results p ON p.lab_id=a.lab_id AND p.revision=a.revision AND p.submission_id=a.submission_id
		JOIN lab_publications pub ON pub.lab_id=a.lab_id AND pub.revision=a.revision AND pub.active
		JOIN labs l ON l.id=a.lab_id AND l.review_revision=a.revision
		JOIN constraint_reviews cr ON cr.submission_id=a.submission_id AND cr.constraint_id=a.constraint_id
			AND cr.review_revision=a.revision AND cr.decision='violation' AND cr.applied_deduction>0
		JOIN lab_constraints c ON c.id=a.constraint_id AND c.lab_id=a.lab_id
		WHERE a.lab_id=$1 AND a.id=$2
		FOR UPDATE OF a,p`, lab, id).Scan(&submission, &revision, &status, &baseDeduction, &appealedDeduction)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not-found", "Appeal not found", "The appeal was not found in an active publication.")
		return
	}
	if err != nil {
		internal(w)
		return
	}
	if status != "pending" {
		fail(w, 409, "appeal-already-decided", "Appeal already decided", "A decided appeal cannot be reopened.")
		return
	}
	var previous float64
	err = tx.QueryRow(ctx, `SELECT COALESCE(
		(SELECT new_mark::float8 FROM mark_adjustments
		 WHERE lab_id=$1 AND revision=$2 AND submission_id=$3
		 ORDER BY created_at DESC,id DESC LIMIT 1),
		GREATEST(0,10-$4))`, lab, revision, submission, baseDeduction).Scan(&previous)
	if err != nil {
		internal(w)
		return
	}
	if _, err = tx.Exec(ctx, `UPDATE appeals SET status=$3,decided_by=$4,decision_reason=$5,decided_at=now()
		WHERE id=$1 AND lab_id=$2 AND status='pending'`, id, lab, in.Decision, actor, strings.TrimSpace(in.Reason)); err != nil {
		internal(w)
		return
	}
	updatedMark := previous // a rejection leaves the current mark as it is
	if in.Decision == "accepted" {
		var manualExists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM mark_adjustments
			WHERE lab_id=$1 AND revision=$2 AND submission_id=$3 AND kind='manual')`,
			lab, revision, submission).Scan(&manualExists); err != nil {
			internal(w)
			return
		}
		if manualExists {
			updatedMark = math.Min(10, previous+appealedDeduction)
		} else {
			var accepted float64
			if err = tx.QueryRow(ctx, `SELECT COALESCE(sum(cr.applied_deduction),0)::float8
				FROM appeals a JOIN constraint_reviews cr
					ON cr.submission_id=a.submission_id AND cr.constraint_id=a.constraint_id AND cr.review_revision=a.revision
				WHERE a.lab_id=$1 AND a.revision=$2 AND a.submission_id=$3 AND a.status='accepted'`,
				lab, revision, submission).Scan(&accepted); err != nil {
				internal(w)
				return
			}
			updatedMark = math.Max(0, 10-(baseDeduction-accepted))
		}
		if _, err = tx.Exec(ctx, `INSERT INTO mark_adjustments
			(id,lab_id,revision,submission_id,kind,appeal_id,actor_id,reason,previous_mark,new_mark)
			VALUES($1,$2,$3,$4,'appeal',$5,$6,$7,$8,$9)`,
			uuid.New(), lab, revision, submission, id, actor, strings.TrimSpace(in.Reason), previous, updatedMark); err != nil {
			internal(w)
			return
		}
	}
	if err = tx.Commit(ctx); err != nil {
		internal(w)
		return
	}
	jsonResponse(w, map[string]any{
		"id": id.String(), "status": in.Decision, "decidedBy": actor,
		"decisionReason": strings.TrimSpace(in.Reason), "mark": updatedMark,
	})
}

func (s *Server) assignedTAForSubmission(w http.ResponseWriter, r *http.Request, submission uuid.UUID) (string, string, bool) {
	actor, role, ok := s.identity(w, r)
	if !ok {
		return "", "", false
	}
	if role != "ta" {
		fail(w, 403, "forbidden", "Forbidden", "Only an assigned TA may correct a published mark.")
		return "", "", false
	}
	var lab string
	err := s.DB.QueryRow(r.Context(), `SELECT l.id::text FROM submissions s
		JOIN labs l ON l.id=s.lab_id JOIN class_tas t ON t.class_id=l.class_id AND t.ta_id=$2
		WHERE s.id=$1`, submission, actor).Scan(&lab)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 404, "not-found", "Submission not found", "The submission was not found in an assigned lab.")
		return "", "", false
	}
	if err != nil {
		internal(w)
		return "", "", false
	}
	return actor, lab, true
}

func (s *Server) correctPublishedMark(w http.ResponseWriter, r *http.Request) {
	submission, err := uuid.Parse(chi.URLParam(r, "submissionId"))
	if err != nil {
		fail(w, 404, "not-found", "Submission not found", "The submission was not found.")
		return
	}
	actor, lab, ok := s.assignedTAForSubmission(w, r, submission)
	if !ok {
		return
	}
	if !s.validOrigin(r) {
		fail(w, 403, "invalid-origin", "Invalid origin", "The request origin is not allowed.")
		return
	}
	var in struct {
		Mark   float64 `json:"mark"`
		Reason string  `json:"reason"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8*1024))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF ||
		math.IsNaN(in.Mark) || math.IsInf(in.Mark, 0) || in.Mark < 0 || in.Mark > 10 ||
		!validDecisionReason(in.Reason) {
		fail(w, 400, "invalid-request", "Mark and reason required", "Provide a mark from 0 through 10 and a reason.")
		return
	}
	ctx := r.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(ctx)
	var revision int64
	var baseDeduction float64
	err = tx.QueryRow(ctx, `SELECT p.revision,p.deduction::float8
		FROM published_results p JOIN lab_publications pub ON pub.lab_id=p.lab_id AND pub.revision=p.revision AND pub.active
		JOIN labs l ON l.id=p.lab_id AND l.review_revision=p.revision
		WHERE p.lab_id=$1 AND p.submission_id=$2 FOR UPDATE OF p`, lab, submission).Scan(&revision, &baseDeduction)
	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, 409, "mark-not-published", "Mark unavailable", "Only a currently published mark can be corrected.")
		return
	}
	if err != nil {
		internal(w)
		return
	}
	var previous float64
	if err = tx.QueryRow(ctx, `SELECT COALESCE(
		(SELECT new_mark::float8 FROM mark_adjustments WHERE lab_id=$1 AND revision=$2 AND submission_id=$3
		 ORDER BY created_at DESC,id DESC LIMIT 1),GREATEST(0,10-$4))`,
		lab, revision, submission, baseDeduction).Scan(&previous); err != nil {
		internal(w)
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if _, err = tx.Exec(ctx, `INSERT INTO mark_adjustments
		(id,lab_id,revision,submission_id,kind,actor_id,reason,previous_mark,new_mark)
		VALUES($1,$2,$3,$4,'manual',$5,$6,$7,$8)`,
		uuid.New(), lab, revision, submission, actor, reason, previous, in.Mark); err != nil {
		internal(w)
		return
	}
	if err = tx.Commit(ctx); err != nil {
		internal(w)
		return
	}
	jsonResponse(w, map[string]any{"mark": in.Mark, "previousMark": previous, "reason": reason, "actorId": actor})
}
