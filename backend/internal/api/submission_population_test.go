package api

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCountedSubmissionsAreLatestEligible(t *testing.T) {
	f := newDeadlineFixture(t)
	student := uuid.NewString()
	f.exec(t, `INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused','student')`, student, student+"@example.test")
	deadline := time.Date(2030, 6, 1, 12, 0, 0, 0, time.UTC)
	f.exec(t, `UPDATE labs SET deadline=$2 WHERE id=$1`, f.lab, deadline)

	olderAccepted := "00000000-0000-4000-8000-000000000001"
	newerWrongAnswer := "00000000-0000-4000-8000-000000000002"
	tieWinner := "00000000-0000-4000-8000-000000000003"
	lateAccepted := "00000000-0000-4000-8000-000000000004"
	records := []struct {
		id, source, verdict string
		at                  time.Time
	}{
		{olderAccepted, "older", "Accepted", deadline.Add(-time.Hour)},
		{newerWrongAnswer, "newer-wa", "Wrong Answer", deadline.Add(-time.Minute)},
		{tieWinner, "tie-winner", "Wrong Answer", deadline.Add(-time.Minute)},
		{lateAccepted, "late", "Accepted", deadline.Add(time.Second)},
	}
	for _, row := range records {
		f.exec(t, `INSERT INTO submissions(id,lab_id,student_id,source,created_at) VALUES($1,$2,$3,$4,$5)`,
			row.id, f.lab, student, []byte(row.source), row.at)
	}

	var got string
	err := f.db.QueryRow(context.Background(), `SELECT id::text FROM (`+countedSubmissions+`) counted`, f.lab).Scan(&got)
	if err != nil {
		t.Fatal(err)
	}
	if got != tieWinner {
		t.Fatalf("counted submission %s, want latest pre-deadline submission %s (not older Accepted or later late row)", got, tieWinner)
	}
}
