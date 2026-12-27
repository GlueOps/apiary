package bee

import (
	"encoding/json"
	"log/slog"
)

// resultForReport turns a stored task result (JSON text) into the shape the
// generated SDK's ReportRequestBody.SetResult takes. Empty or unreadable means
// no result: a report must never fail over a result, because the outcome it
// carries matters more than the detail, and a result that cannot be read now
// will not become readable on the next attempt.
func resultForReport(stored string) map[string]*interface{} {
	if stored == "" {
		return nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(stored), &obj); err != nil || obj == nil {
		slog.Warn("a stored task result is not a JSON object; reporting without it", "error", err)
		return nil
	}
	out := make(map[string]*interface{}, len(obj))
	for k, v := range obj {
		boxed := v // already interface{}: obj is map[string]any
		out[k] = &boxed
	}
	return out
}
