package semantic

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"leetkob/backend/internal/hardrules"
)

func TestConfirmationPreservesValidatedCitations(t *testing.T) {
	for _, tc := range []struct {
		name, decision string
		line           int
		text           string
		want           string
		wantLines      []int
	}{
		{"different proof", "violation", 2, "int other = 2;", "violation", []int{1, 2}},
		{"same proof", "violation", 1, "int value = 1;", "violation", []int{1}},
		{"disagreement", "pass", 2, "int other = 2;", "unsure", nil},
		{"uncertain", "unsure", 0, "", "unsure", nil},
		{"invented proof", "violation", 2, "invented", "unsure", nil},
		{"out of range", "violation", 9, "int other = 2;", "unsure", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			source := "int value = 1; // synthetic comment\nint other = 2;"
			model := fakeModel(func(_ context.Context, request Request) ([]byte, error) {
				calls++
				line, text, decision := 1, strings.Split(request.Source, "\n")[0], "violation"
				if calls == 2 {
					line, text, decision = tc.line, tc.text, tc.decision
					if tc.line == 1 {
						text = strings.Split(request.Source, "\n")[0]
					}
				}
				evidence := []hardrules.Evidence{}
				if line != 0 {
					evidence = append(evidence, hardrules.Evidence{Line: line, Text: text})
				}
				return json.Marshal(map[string]any{"verdicts": []any{map[string]any{
					"constraintId": "numeric", "verdict": decision, "evidence": evidence,
				}}})
			})
			out := (Checker{Enabled: true, Model: model}).Check(context.Background(), "Synthetic review", []byte(source),
				[]hardrules.Constraint{{ID: "numeric", Text: "Use a floating point quantity"}},
				[]hardrules.Verdict{{ConstraintID: "numeric", Source: "semantic_pending"}})
			if calls != 2 || len(out) != 1 || out[0].Verdict != tc.want || len(out[0].Evidence) != len(tc.wantLines) {
				t.Fatalf("calls=%d result=%+v", calls, out)
			}
			for i, line := range tc.wantLines {
				if out[0].Evidence[i].Line != line || out[0].Evidence[i].Text != strings.Split(source, "\n")[line-1] {
					t.Fatalf("original validated citation lost: %+v", out[0])
				}
			}
		})
	}
}
