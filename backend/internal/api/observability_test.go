package api

import (
	"net/http"
	"strings"
	"testing"
)

// Removing the read-only role/assignment guard must disclose neither metrics
// nor correlation records to students or another class's TA.
func TestObservabilityAccessAndPayloadBoundary(t *testing.T) {
	f := newAppealFixture(t)
	for _, path := range []string{"/observability", "/observability/labs/" + f.lab} {
		for _, user := range []string{"", f.student, f.otherTA} {
			out := f.request(http.MethodGet, path, "", user)
			if out.Code != 401 && out.Code != 403 && out.Code != 404 {
				t.Fatalf("telemetry disclosed to %q: %d %s", user, out.Code, out.Body)
			}
		}
	}
	out := f.request(http.MethodGet, "/observability/labs/"+f.lab, "", f.ta)
	if out.Code != http.StatusOK {
		t.Fatalf("assigned TA dashboard: %d %s", out.Code, out.Body)
	}
	for _, field := range []string{"queueDepth", "oldestJobSeconds", "requestRate", "judgeDuration", "modelCalls", "unsureShare", "budget", "slo", "alerts", "spans"} {
		if !strings.Contains(out.Body.String(), `"`+field+`"`) {
			t.Fatalf("missing dashboard signal %s: %s", field, out.Body)
		}
	}
	for _, secret := range []string{"int main", "password_hash", "unused", "prompt", "sourceCode"} {
		if strings.Contains(out.Body.String(), secret) {
			t.Fatalf("telemetry exposes payload field %q", secret)
		}
	}
}
