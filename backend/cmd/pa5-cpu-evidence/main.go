// Local evidence helper, not a production service.
package main

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"leetkob/backend/internal/sandbox"
)

func main() {
	start := time.Now()
	result, err := (sandbox.Runner{
		Image: "leetkob-sandbox:pa5-a32286d",
		Wall:  20 * time.Second,
	}).Run(context.Background(), []byte("int main(){for(;;) {}}\n"), "", "run")
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	elapsed := time.Since(start)
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"startedAt": start.UTC(), "elapsedMS": elapsed.Milliseconds(),
		"wallFallbackMS": 20000, "verdict": result.Verdict, "error": detail,
	})
	if err != nil || result.Verdict != "Time Limit Exceeded" || elapsed >= 20*time.Second {
		os.Exit(1)
	}
}
