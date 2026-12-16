package app

import (
	"net/http"
	"time"

	"ai-med/backend/internal/httpx"
)

// getDoctorSummary builds a compact, deterministic summary for a planned visit.
// It deliberately uses buildPatientContext, which excludes OCR values awaiting review.
func (a *App) getDoctorSummary(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	pc, err := a.buildPatientContext(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось собрать сводку для врача")
		return
	}
	recommendations, err := a.exportRecommendations(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось загрузить рекомендации")
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"generated_at":    time.Now().Format(time.RFC3339),
		"profile":         pc.Profile,
		"diagnoses":       pc.Diagnoses,
		"medications":     pc.Medications,
		"measurements":    pc.Measurements,
		"indicators":      pc.Indicators,
		"abnormal":        pc.abnormal(),
		"recommendations": recommendations,
		"pending_count":   pc.PendingIndicators,
		"empty":           !pc.HasAny,
	})
}
