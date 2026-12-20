package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"time"
)

// time.Parse alone accepts malformed RFC3339 wire forms.
var deadlineTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func parseDeadline(raw json.RawMessage) (*time.Time, error) {
	if len(raw) == 0 {
		return nil, nil // Creation-only compatibility; recovery requires explicit.
	}
	var value string
	if json.Unmarshal(raw, &value) != nil || !deadlineTimestamp.MatchString(value) {
		return nil, errors.New("invalid deadline")
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || parsed.IsZero() || parsed.Year() < 1 {
		return nil, errors.New("invalid deadline")
	}
	return &parsed, nil
}

func (s *Server) configureDeadline(w http.ResponseWriter, r *http.Request) {
	actor, lab, ok := s.assignedTA(w, r)
	if !ok {
		return
	}
	if !s.validOrigin(r) {
		fail(w, 403, "invalid-origin", "Invalid origin", "The request origin is not allowed.")
		return
	}
	var in struct {
		Deadline json.RawMessage `json:"deadline"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
		fail(w, 400, "invalid-request", "Invalid request", "Provide an explicit valid RFC3339 deadline.")
		return
	}
	deadline, err := parseDeadline(in.Deadline)
	if err != nil || deadline == nil {
		fail(w, 400, "invalid-request", "Invalid request", "Provide an explicit valid RFC3339 deadline.")
		return
	}
	tx, err := s.DB.Begin(r.Context())
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback(r.Context())
	var previous *time.Time
	if err = tx.QueryRow(r.Context(), `SELECT deadline FROM labs WHERE id=$1 FOR UPDATE`, lab).Scan(&previous); err != nil {
		internal(w)
		return
	}
	if previous != nil {
		fail(w, 409, "deadline-already-set", "Deadline already set", "The deadline is already configured and cannot be rewritten.")
		return
	}
	var published bool
	if err = tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM lab_publications WHERE lab_id=$1)`, lab).Scan(&published); err != nil {
		internal(w)
		return
	}
	if published {
		fail(w, 409, "lab-already-published", "Lab already published", "A previously published lab cannot use deadline recovery.")
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE labs SET deadline=$2 WHERE id=$1`, lab, deadline); err != nil {
		internal(w)
		return
	}
	var at time.Time
	if err = tx.QueryRow(r.Context(), `INSERT INTO lab_deadline_history(lab_id,configured_by,new_deadline)
 VALUES($1,$2,$3) RETURNING configured_at`, lab, actor, deadline).Scan(&at); err != nil {
		internal(w)
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		internal(w)
		return
	}
	jsonResponse(w, map[string]any{"deadline": deadline, "configuredBy": actor, "configuredAt": at})
}
