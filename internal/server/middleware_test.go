package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// The logging middleware wraps http.ResponseWriter. A wrapper that does not
// forward the optional interfaces hides them from handlers, which breaks
// WebSocket upgrades (Hijacker) and SSE (Flusher).
func TestStatusRecorderForwardsOptionalInterfaces(t *testing.T) {
	rec := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}

	if _, ok := any(rec).(http.Flusher); !ok {
		t.Error("statusRecorder does not implement http.Flusher")
	}
	if _, ok := any(rec).(http.Hijacker); !ok {
		t.Error("statusRecorder does not implement http.Hijacker")
	}
	if err := http.NewResponseController(rec).Flush(); err != nil {
		t.Errorf("ResponseController.Flush through wrapper: %v", err)
	}
}
