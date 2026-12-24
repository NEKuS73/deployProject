package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"deployProj/internal/flagstore"
	"deployProj/internal/metrics"
)

func newTestHandler() *http.ServeMux {
	h := New(
		flagstore.New(),
		metrics.New(),
		slog.New(slog.NewJSONHandler(io.Discard, nil)),
	)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /flags", h.CreateOrUpdateFlag)
	mux.HandleFunc("GET /flags", h.ListFlags)
	mux.HandleFunc("GET /flags/{name}/evaluate", h.EvaluateFlag)
	mux.HandleFunc("GET /health", h.Health)
	return mux
}

func TestEvaluateFlagDistribution(t *testing.T) {
	mux := newTestHandler()

	body := []byte(`{"name":"new_checkout","enabled":true,"rollout":50}`)
	req := httptest.NewRequest(http.MethodPost, "/flags", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create flag: got %d, want 200", rec.Code)
	}

	on, off := 0, 0
	for i := 0; i < 100; i++ {
		req := httptest.NewRequest(http.MethodGet,
			"/flags/new_checkout/evaluate?user_id=u"+strconv.Itoa(i), nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("evaluate: got %d", rec.Code)
		}
		var res struct {
			Enabled bool `json:"enabled"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &res)
		if res.Enabled {
			on++
		} else {
			off++
		}
	}
	if on == 0 || off == 0 {
		t.Fatalf("expected both on and off, got on=%d off=%d", on, off)
	}
}

func TestInvalidRollout(t *testing.T) {
	mux := newTestHandler()

	body := []byte(`{"name":"bad","enabled":true,"rollout":150}`)
	req := httptest.NewRequest(http.MethodPost, "/flags", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
