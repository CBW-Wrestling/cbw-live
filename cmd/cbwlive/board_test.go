package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cbwlive/assets"
	"cbwlive/internal/live"
)

func TestBoardHandler(t *testing.T) {
	s := live.NewSyncer(nil, nil, live.NewStore(), "", 0, nil)
	rec := httptest.NewRecorder()
	boardHandler(s)(rec, httptest.NewRequest(http.MethodGet, "/api/board?mat=A,B", nil))
	body := rec.Body.String()
	a, b := strings.Index(body, `"mat":"A"`), strings.Index(body, `"mat":"B"`)
	if rec.Code != http.StatusOK || a < 0 || b < a {
		t.Fatalf("%d %s", rec.Code, body)
	}
}

func TestEmbeddedClubNames(t *testing.T) {
	if got := clubNames(t.TempDir(), assets.Files)()["81"]; got != "SESI" {
		t.Fatalf("81 = %q", got)
	}
}
