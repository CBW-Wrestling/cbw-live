package webhook

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbwlive/internal/live"
)

// O aviso do cbw-teams (mesmo formato e token) é aceito e pede a releitura.
func TestTeamsNoticeTriggers(t *testing.T) {
	log, err := live.NewRecorder(t.TempDir(), "webhooks.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	calls := 0
	h := &Handler{Token: "x", Enforce: true, Log: log, OnEvent: func(_, _, _ string) { calls++ }}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/webhook/arena",
		strings.NewReader(`{"entity":"Fight","action":"update","id":"0","token":"x"}`)))
	if rec.Code != http.StatusNoContent || calls != 1 {
		t.Fatalf("status %d, chamadas %d", rec.Code, calls)
	}
}
