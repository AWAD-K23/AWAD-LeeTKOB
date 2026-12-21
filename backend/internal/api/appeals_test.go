package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type appealFixture struct {
	db              *pgxpool.Pool
	server          *Server
	student, other  string
	ta, otherTA     string
	lab, submission string
	constraintOne   string
	constraintTwo   string
	publishedAt     time.Time
	request         func(method, path, body, user string) *httptest.ResponseRecorder
	exec            func(sql string, args ...any)
}

func newAppealFixture(t *testing.T) *appealFixture {
	t.Helper()
	db := publicationDB(t)
	ctx := context.Background()
	f := &appealFixture{
		db:            db,
		student:       uuid.NewString(),
		other:         uuid.NewString(),
		ta:            uuid.NewString(),
		otherTA:       uuid.NewString(),
		lab:           uuid.NewString(),
		submission:    uuid.NewString(),
		constraintOne: uuid.NewString(),
		constraintTwo: uuid.NewString(),
	}
	f.exec = func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	ownClass, otherClass := uuid.NewString(), uuid.NewString()
	for _, user := range []struct{ id, role string }{
		{f.student, "student"}, {f.other, "student"}, {f.ta, "ta"}, {f.otherTA, "ta"},
	} {
		f.exec(`INSERT INTO users(id,email,password_hash,role) VALUES($1,$2,'unused',$3)`,
			user.id, user.id+"@example.test", user.role)
	}
	f.exec(`INSERT INTO classes(id,name) VALUES($1,'Own'),($2,'Other')`, ownClass, otherClass)
	f.exec(`INSERT INTO class_tas(class_id,ta_id) VALUES($1,$2),($3,$4)`, ownClass, f.ta, otherClass, f.otherTA)
	f.exec(`INSERT INTO labs(id,title,class_id,deadline) VALUES($1,'Appeals',$2,'2000-01-01T00:00:00Z')`, f.lab, ownClass)
	f.exec(`INSERT INTO enrollments(lab_id,student_id) VALUES($1,$2)`, f.lab, f.student)
	f.exec(`INSERT INTO submissions(id,lab_id,student_id,source,created_at) VALUES($1,$2,$3,'int main() {}',now())`,
		f.submission, f.lab, f.student)
	f.exec(`INSERT INTO jobs(id,submission_id,status) VALUES($1,$2,'completed')`, uuid.NewString(), f.submission)
	f.exec(`INSERT INTO judge_results(submission_id,verdict,detail) VALUES($1,'Accepted','OK')`, f.submission)
	f.exec(`INSERT INTO lab_constraints(id,lab_id,description,deduction) VALUES
		($1,$3,'Use merge sort',3),($2,$3,'Do not call std::sort',4)`,
		f.constraintOne, f.constraintTwo, f.lab)
	f.exec(`INSERT INTO constraint_verdicts(submission_id,constraint_id,verdict,source) VALUES
		($1,$2,'violation','hard_rule'),($1,$3,'violation','model')`,
		f.submission, f.constraintOne, f.constraintTwo)
	var revision int64
	if err := db.QueryRow(ctx, `SELECT review_revision FROM labs WHERE id=$1`, f.lab).Scan(&revision); err != nil {
		t.Fatal(err)
	}
	f.exec(`INSERT INTO constraint_reviews(submission_id,constraint_id,ta_id,decision,evidence,applied_deduction,review_revision)
		VALUES($1,$2,$3,'violation','[]',3,$4),($1,$5,$3,'violation','[]',4,$4)`,
		f.submission, f.constraintOne, f.ta, revision, f.constraintTwo)
	f.publishedAt = time.Now().UTC().Truncate(time.Microsecond).Add(-time.Hour)
	f.exec(`INSERT INTO lab_publications(lab_id,revision,published_by,published_at,active) VALUES($1,$2,$3,$4,true)`,
		f.lab, revision, f.ta, f.publishedAt)
	f.exec(`INSERT INTO published_results(lab_id,revision,submission_id,deduction) VALUES($1,$2,$3,7)`,
		f.lab, revision, f.submission)

	store := pgxstore.NewWithCleanupInterval(db, 0)
	t.Cleanup(store.StopCleanup)
	sessions := scs.New()
	sessions.Store = store
	f.server = &Server{DB: db, Sessions: sessions, Origin: "http://localhost:5173"}
	h := f.server.Routes()
	cookies := map[string]*http.Cookie{}
	for _, user := range []string{f.student, f.other, f.ta, f.otherTA} {
		loaded, err := sessions.Load(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		sessions.Put(loaded, "user_id", user)
		token, _, err := sessions.Commit(loaded)
		if err != nil {
			t.Fatal(err)
		}
		cookies[user] = &http.Cookie{Name: sessions.Cookie.Name, Value: token}
	}
	f.request = func(method, path, body, user string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", f.server.Origin)
		r.Header.Set("Content-Type", "application/json")
		if cookies[user] != nil {
			r.AddCookie(cookies[user])
		}
		out := httptest.NewRecorder()
		h.ServeHTTP(out, r)
		return out
	}
	f.server.Now = func() time.Time { return time.Now().UTC() }
	return f
}

func TestAppealFlowKeepsPublishedSnapshotAndRecordsBothDecisions(t *testing.T) {
	f := newAppealFixture(t)
	resultPath := "/submissions/" + f.submission + "/published-result"
	result := f.request(http.MethodGet, resultPath, "", f.student)
	if result.Code != http.StatusOK {
		t.Fatalf("published result: %d %s", result.Code, result.Body)
	}
	var initial struct {
		Mark         float64 `json:"mark"`
		OriginalMark float64 `json:"originalMark"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &initial); err != nil {
		t.Fatal(err)
	}
	if initial.Mark != 3 || initial.OriginalMark != 3 {
		t.Fatalf("initial mark snapshot: %+v", initial)
	}

	appealPath := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
	const explanation = "I used merge sort and did not violate this constraint."
	var outcomes [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i := range outcomes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outcomes[i] = f.request(http.MethodPost, appealPath, `{"explanation":"`+explanation+`"}`, f.student)
		}(i)
	}
	wg.Wait()
	created := -1
	conflicts := 0
	for i, out := range outcomes {
		switch out.Code {
		case http.StatusCreated:
			created = i
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("concurrent appeal %d: %d %s", i, out.Code, out.Body)
		}
	}
	if created < 0 || conflicts != 1 {
		t.Fatalf("duplicate appeal outcomes: %d/%d", created, conflicts)
	}
	var appeal struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(outcomes[created].Body.Bytes(), &appeal); err != nil || appeal.ID == "" {
		t.Fatalf("appeal response %s: %v", outcomes[created].Body, err)
	}

	queue := f.request(http.MethodGet, "/labs/"+f.lab+"/appeals", "", f.ta)
	if queue.Code != http.StatusOK || !strings.Contains(queue.Body.String(), explanation) {
		t.Fatalf("assigned TA queue: %d %s", queue.Code, queue.Body)
	}
	if denied := f.request(http.MethodGet, "/labs/"+f.lab+"/appeals", "", f.otherTA); denied.Code != http.StatusNotFound {
		t.Fatalf("unassigned TA queue: %d %s", denied.Code, denied.Body)
	}
	if denied := f.request(http.MethodPost, fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, appeal.ID),
		`{"decision":"accepted","reason":"Reviewed."}`, f.other); denied.Code != http.StatusForbidden {
		t.Fatalf("student decision attempt: %d %s", denied.Code, denied.Body)
	}
	if denied := f.request(http.MethodPost, fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, appeal.ID),
		`{"decision":"accepted","reason":"Reviewed."}`, f.ta); denied.Code != http.StatusOK {
		t.Fatalf("accept appeal: %d %s", denied.Code, denied.Body)
	}
	if duplicate := f.request(http.MethodPost, fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, appeal.ID),
		`{"decision":"rejected","reason":"Actually no."}`, f.ta); duplicate.Code != http.StatusConflict {
		t.Fatalf("accepted appeal reopened: %d %s", duplicate.Code, duplicate.Body)
	}

	result = f.request(http.MethodGet, resultPath, "", f.student)
	if result.Code != http.StatusOK {
		t.Fatalf("updated published result: %d %s", result.Code, result.Body)
	}
	var accepted struct {
		Mark         float64 `json:"mark"`
		OriginalMark float64 `json:"originalMark"`
		Deduction    float64 `json:"originalDeduction"`
		History      []struct {
			Previous float64 `json:"previousMark"`
			New      float64 `json:"newMark"`
			Reason   string  `json:"reason"`
			Actor    string  `json:"actorId"`
			At       string  `json:"createdAt"`
		} `json:"markHistory"`
	}
	if err := json.Unmarshal(result.Body.Bytes(), &accepted); err != nil {
		t.Fatal(err)
	}
	if accepted.Mark != 6 || accepted.OriginalMark != 3 || accepted.Deduction != 7 ||
		len(accepted.History) != 1 || accepted.History[0].Previous != 3 ||
		accepted.History[0].New != 6 || accepted.History[0].Reason != "Reviewed." ||
		accepted.History[0].Actor != f.ta || accepted.History[0].At == "" {
		t.Fatalf("accepted result/history: %s", result.Body)
	}

	secondPath := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintTwo)
	rejectedAppeal := f.request(http.MethodPost, secondPath,
		`{"explanation":"The submitted algorithm satisfies this requirement."}`, f.student)
	if rejectedAppeal.Code != http.StatusCreated {
		t.Fatalf("second per-deduction appeal: %d %s", rejectedAppeal.Code, rejectedAppeal.Body)
	}
	var second struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(rejectedAppeal.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	rejectPath := fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, second.ID)
	if missingReason := f.request(http.MethodPost, rejectPath, `{"decision":"rejected","reason":" "}`, f.ta); missingReason.Code != http.StatusBadRequest {
		t.Fatalf("rejection without reason: %d %s", missingReason.Code, missingReason.Body)
	}
	rejected := f.request(http.MethodPost, rejectPath,
		`{"decision":"rejected","reason":"The source violates the requirement."}`, f.ta)
	if rejected.Code != http.StatusOK {
		t.Fatalf("reject appeal: %d %s", rejected.Code, rejected.Body)
	}
	result = f.request(http.MethodGet, resultPath, "", f.student)
	if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), "The source violates the requirement.") {
		t.Fatalf("student cannot see rejection reason: %d %s", result.Code, result.Body)
	}
	// A rejection leaves the mark unchanged, and the decision response must say so
	// (it reported 0 on the public deployment on 21 Dec).
	var decided, current struct {
		Mark float64 `json:"mark"`
	}
	if json.Unmarshal(rejected.Body.Bytes(), &decided) != nil || json.Unmarshal(result.Body.Bytes(), &current) != nil ||
		decided.Mark != current.Mark {
		t.Fatalf("rejection response mark %v, student's current mark %v", decided.Mark, current.Mark)
	}
	var snapshot float64
	if err := f.db.QueryRow(context.Background(), `SELECT deduction::float8 FROM published_results WHERE lab_id=$1`, f.lab).Scan(&snapshot); err != nil || snapshot != 7 {
		t.Fatalf("original publication snapshot changed: %v (%v)", snapshot, err)
	}
}

func TestAppealGuardsAndManualCorrectionAreSeparate(t *testing.T) {
	t.Run("appeal window is inclusive through seven days", func(t *testing.T) {
		f := newAppealFixture(t)
		f.server.Now = func() time.Time { return f.publishedAt.Add(7 * 24 * time.Hour) }
		path := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
		out := f.request(http.MethodPost, path, `{"explanation":"I did not violate the constraint."}`, f.student)
		if out.Code != http.StatusCreated {
			t.Fatalf("at seven-day boundary: %d %s", out.Code, out.Body)
		}
	})
	t.Run("late, non-owner, and not-published appeals are refused", func(t *testing.T) {
		f := newAppealFixture(t)
		path := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
		f.server.Now = func() time.Time { return f.publishedAt.Add(7*24*time.Hour + time.Microsecond) }
		if out := f.request(http.MethodPost, path, `{"explanation":"I did not violate the constraint."}`, f.student); out.Code != http.StatusConflict {
			t.Fatalf("after seven days: %d %s", out.Code, out.Body)
		}
		f.server.Now = func() time.Time { return f.publishedAt.Add(time.Hour) }
		if out := f.request(http.MethodPost, path, `{"explanation":"I did not violate the constraint."}`, f.other); out.Code != http.StatusNotFound {
			t.Fatalf("cross-student appeal: %d %s", out.Code, out.Body)
		}
		f.exec(`UPDATE lab_publications SET active=false WHERE lab_id=$1`, f.lab)
		if out := f.request(http.MethodPost, path, `{"explanation":"I did not violate the constraint."}`, f.student); out.Code != http.StatusConflict {
			t.Fatalf("pre-publication appeal: %d %s", out.Code, out.Body)
		}
	})
	t.Run("future publication timestamps cannot be appealed", func(t *testing.T) {
		f := newAppealFixture(t)
		future := time.Now().UTC().Add(time.Minute)
		f.exec(`UPDATE lab_publications SET published_at=$2 WHERE lab_id=$1`, f.lab, future)
		f.server.Now = func() time.Time { return time.Now().UTC() }
		path := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
		if out := f.request(http.MethodPost, path, `{"explanation":"I did not violate this constraint."}`, f.student); out.Code != http.StatusConflict {
			t.Fatalf("future publication timestamp: %d %s", out.Code, out.Body)
		}
		result := f.request(http.MethodGet, "/submissions/"+f.submission+"/published-result", "", f.student)
		if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"canAppeal":false`) {
			t.Fatalf("future publication incorrectly enables appeal in UI response: %d %s", result.Code, result.Body)
		}
	})
	t.Run("explanation requires a sentence and manual correction is distinct", func(t *testing.T) {
		f := newAppealFixture(t)
		path := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
		if out := f.request(http.MethodPost, path, `{"explanation":"I disagree"}`, f.student); out.Code != http.StatusBadRequest {
			t.Fatalf("explanation without a sentence: %d %s", out.Code, out.Body)
		}
		if out := f.request(http.MethodPost, path, `{"explanation":"."}`, f.student); out.Code != http.StatusBadRequest {
			t.Fatalf("punctuation without an explanation: %d %s", out.Code, out.Body)
		}
		created := f.request(http.MethodPost, path,
			`{"explanation":"This constraint is not violated by my solution."}`, f.student)
		var appeal struct {
			ID string `json:"id"`
		}
		if created.Code != http.StatusCreated || json.Unmarshal(created.Body.Bytes(), &appeal) != nil {
			t.Fatalf("create appeal for reason validation: %d %s", created.Code, created.Body)
		}
		if out := f.request(http.MethodPost, fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, appeal.ID),
			`{"decision":"accepted","reason":"."}`, f.ta); out.Code != http.StatusBadRequest {
			t.Fatalf("punctuation without a decision reason: %d %s", out.Code, out.Body)
		}
		if out := f.request(http.MethodPost, "/submissions/"+f.submission+"/manual-mark",
			`{"mark":8,"reason":"Manual correction after checking the rubric."}`, f.ta); out.Code != http.StatusOK {
			t.Fatalf("manual correction: %d %s", out.Code, out.Body)
		}
		if out := f.request(http.MethodPost, "/submissions/"+f.submission+"/manual-mark",
			`{"mark":8,"reason":"Again."}`, f.student); out.Code != http.StatusForbidden {
			t.Fatalf("student manual correction attempt: %d %s", out.Code, out.Body)
		}
		result := f.request(http.MethodGet, "/submissions/"+f.submission+"/published-result", "", f.student)
		if result.Code != http.StatusOK || !strings.Contains(result.Body.String(), `"mark":8`) ||
			!strings.Contains(result.Body.String(), "Manual correction after checking the rubric.") {
			t.Fatalf("manual mark history: %d %s", result.Code, result.Body)
		}
	})
}

func TestAppealDecisionRaceCreatesOneTransitionAndAdjustment(t *testing.T) {
	f := newAppealFixture(t)
	appealPath := fmt.Sprintf("/submissions/%s/constraints/%s/appeals", f.submission, f.constraintOne)
	created := f.request(http.MethodPost, appealPath,
		`{"explanation":"I followed the required algorithm and did not violate this constraint."}`, f.student)
	if created.Code != http.StatusCreated {
		t.Fatalf("create appeal: %d %s", created.Code, created.Body)
	}
	var appeal struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &appeal); err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/labs/%s/appeals/%s/decision", f.lab, appeal.ID)
	var responses [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i, decision := range []string{"accepted", "rejected"} {
		wg.Add(1)
		go func(i int, decision string) {
			defer wg.Done()
			responses[i] = f.request(http.MethodPost, path,
				fmt.Sprintf(`{"decision":%q,"reason":"Reviewed the submitted evidence."}`, decision), f.ta)
		}(i, decision)
	}
	wg.Wait()
	successes, conflicts := 0, 0
	for _, response := range responses {
		switch response.Code {
		case http.StatusOK:
			successes++
		case http.StatusConflict:
			conflicts++
		default:
			t.Fatalf("decision race: %d %s", response.Code, response.Body)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("decision race returned %d successes and %d conflicts", successes, conflicts)
	}
	var adjustments int
	if err := f.db.QueryRow(context.Background(),
		`SELECT count(*) FROM mark_adjustments WHERE appeal_id=$1`, appeal.ID).Scan(&adjustments); err != nil {
		t.Fatal(err)
	}
	if adjustments > 1 {
		t.Fatalf("decision race created %d mark adjustments", adjustments)
	}
	var status string
	if err := f.db.QueryRow(context.Background(), `SELECT status FROM appeals WHERE id=$1`, appeal.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "accepted" && status != "rejected" {
		t.Fatalf("unexpected terminal appeal status %q", status)
	}
	if (status == "accepted" && adjustments != 1) || (status == "rejected" && adjustments != 0) {
		t.Fatalf("status %s has %d adjustments", status, adjustments)
	}
}
