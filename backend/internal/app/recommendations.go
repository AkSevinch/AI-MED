package app

import (
	"net/http"
	"strings"
	"time"

	"ai-med/backend/internal/httpx"
)

// --- FR12: рекомендации врача ---

type recommendationIn struct {
	Text               string  `json:"text"`
	RecommendationDate string  `json:"recommendation_date"`
	Specialty          *string `json:"specialty"`
	ControlDate        *string `json:"control_date"`
	Status             string  `json:"status"`
}

var recStatuses = map[string]bool{
	"active":    true,
	"done":      true,
	"cancelled": true,
}

// validateRecommendation проверяет поля рекомендации (FR12)
func validateRecommendation(in *recommendationIn) string {
	in.Text = strings.TrimSpace(in.Text)
	in.RecommendationDate = strings.TrimSpace(in.RecommendationDate)
	if in.Text == "" {
		return "Текст рекомендации обязателен"
	}
	if _, err := time.Parse("2006-01-02", in.RecommendationDate); err != nil {
		return "Некорректная дата рекомендации"
	}
	if in.Status == "" {
		in.Status = "active"
	}
	if !recStatuses[in.Status] {
		return "Недопустимый статус рекомендации"
	}
	if in.Specialty != nil {
		s := strings.TrimSpace(*in.Specialty)
		if s == "" {
			in.Specialty = nil
		} else {
			*in.Specialty = s
		}
	}
	if in.ControlDate != nil {
		s := strings.TrimSpace(*in.ControlDate)
		if s == "" {
			in.ControlDate = nil
		} else if _, err := time.Parse("2006-01-02", s); err != nil {
			return "Некорректная дата контроля"
		} else if s < in.RecommendationDate {
			return "Дата контроля не может быть раньше даты рекомендации"
		} else {
			*in.ControlDate = s
		}
	}
	return ""
}

func recValues(in *recommendationIn) (specialty, control any) {
	if in.Specialty != nil {
		specialty = *in.Specialty
	}
	if in.ControlDate != nil {
		control = *in.ControlDate
	}
	return specialty, control
}

func (a *App) listRecommendations(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT id, text, recommendation_date, COALESCE(specialty,''),
		        control_date, status, created_at
		 FROM doctor_recommendations WHERE user_id=$1
		 ORDER BY recommendation_date DESC, id DESC`, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось загрузить рекомендации")
		return
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var rid int
		var text, specialty, status string
		var recDate, created time.Time
		var controlDate *time.Time
		if err := rows.Scan(&rid, &text, &recDate, &specialty, &controlDate,
			&status, &created); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "Ошибка чтения данных")
			return
		}
		var control any
		if controlDate != nil {
			control = controlDate.Format("2006-01-02")
		}
		items = append(items, map[string]any{
			"id":                  rid,
			"text":                text,
			"recommendation_date": recDate.Format("2006-01-02"),
			"specialty":           specialty,
			"control_date":        control,
			"status":              status,
			"created_at":          created,
		})
	}
	httpx.JSON(w, http.StatusOK, items)
}

func (a *App) createRecommendation(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	var in recommendationIn
	if !decode(w, r, &in) {
		return
	}
	if msg := validateRecommendation(&in); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	specialty, control := recValues(&in)
	var newID int
	if err := a.db.Pool.QueryRow(r.Context(),
		`INSERT INTO doctor_recommendations
		    (user_id, text, recommendation_date, specialty, control_date, status)
		 VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		id, in.Text, in.RecommendationDate, specialty, control, in.Status,
	).Scan(&newID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось сохранить рекомендацию")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"id": newID, "status": in.Status,
	})
}

func (a *App) updateRecommendation(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	rid, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	var in recommendationIn
	if !decode(w, r, &in) {
		return
	}
	if msg := validateRecommendation(&in); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}
	specialty, control := recValues(&in)
	tag, err := a.db.Pool.Exec(r.Context(),
		`UPDATE doctor_recommendations SET
		    text=$1, recommendation_date=$2, specialty=$3,
		    control_date=$4, status=$5, updated_at=CURRENT_TIMESTAMP
		 WHERE id=$6 AND user_id=$7`,
		in.Text, in.RecommendationDate, specialty, control, in.Status, rid, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось обновить рекомендацию")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "Рекомендация не найдена")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"id": rid, "status": in.Status,
	})
}

func (a *App) deleteRecommendation(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	rid, ok := urlID(r, "id")
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Некорректный id")
		return
	}
	tag, err := a.db.Pool.Exec(r.Context(),
		`DELETE FROM doctor_recommendations WHERE id=$1 AND user_id=$2`, rid, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось удалить рекомендацию")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Error(w, http.StatusNotFound, "Рекомендация не найдена")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
