package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"deployProj/internal/flagstore"
	"deployProj/internal/metrics"
)

type Handler struct {
	store   *flagstore.Store
	metrics *metrics.Metrics
	logger  *slog.Logger
}

func New(s *flagstore.Store, m *metrics.Metrics, l *slog.Logger) *Handler {
	return &Handler{store: s, metrics: m, logger: l}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) CreateOrUpdateFlag(w http.ResponseWriter, r *http.Request) {
	var f flagstore.Flag
	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		h.metrics.ValidationErrors.Inc()
		h.logger.Warn("invalid flag payload", "error", err.Error())
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if err := h.store.Upsert(f); err != nil {
		h.metrics.ValidationErrors.Inc()
		h.logger.Warn("flag validation failed", "flag", f.Name, "rollout", f.Rollout, "error", err.Error())
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	h.metrics.FlagsCreated.Inc()
	h.logger.Info("flag upserted", "flag", f.Name, "enabled", f.Enabled, "rollout", f.Rollout)
	writeJSON(w, http.StatusOK, f)
}

func (h *Handler) ListFlags(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.List())
}

func (h *Handler) EvaluateFlag(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	name := r.PathValue("name")
	userID := r.URL.Query().Get("user_id")

	if userID == "" {
		h.metrics.Evaluations.WithLabelValues(name, "error").Inc()
		h.logger.Error("evaluation failed: missing user_id", "flag", name)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
		return
	}

	f, ok := h.store.Get(name)
	if !ok {
		h.metrics.Evaluations.WithLabelValues(name, "not_found").Inc()
		h.logger.Warn("evaluation for unknown flag", "flag", name, "user_id", userID)
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "flag not found"})
		return
	}

	result := flagstore.Evaluate(f, userID)
	label := "off"
	if result {
		label = "on"
	}
	h.metrics.Evaluations.WithLabelValues(name, label).Inc()
	h.metrics.EvalDuration.WithLabelValues(name).Observe(time.Since(start).Seconds())
	h.logger.Info("flag evaluated", "flag", name, "user_id", userID, "result", label)

	writeJSON(w, http.StatusOK, map[string]any{
		"flag":    name,
		"user_id": userID,
		"enabled": result,
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
