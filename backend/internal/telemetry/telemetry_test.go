package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestSpanHasOneFinishAndParentAndElapsedDuration(t *testing.T) {
	var logs bytes.Buffer
	old := logger.Writer()
	logger.SetOutput(&logs)
	t.Cleanup(func() { logger.SetOutput(old) })
	ctx := With(context.Background(), &Scope{Submission: "submission", Lab: "lab", Parent: "intake"})
	ctx, finish := Start(ctx, "worker", "judge")
	if Get(ctx).Parent == "intake" {
		t.Fatal("child did not acquire span id")
	}
	time.Sleep(time.Millisecond)
	finish("ok")
	finish("error")
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("span finished %d times", len(lines))
	}
	var e Event
	if err := json.Unmarshal([]byte(lines[0]), &e); err != nil {
		t.Fatal(err)
	}
	if e.DurationMS <= 0 || e.DurationMS > 10000 || e.ParentID != "intake" || e.SpanID != Get(ctx).Parent || e.Outcome != "ok" || e.SubmissionID != "submission" {
		t.Fatalf("bad span %+v", e)
	}
}
