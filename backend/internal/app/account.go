package app

import (
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"ai-med/backend/internal/httpx"
)

type passwordChangeIn struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func validatePasswordChange(current, next string) string {
	if strings.TrimSpace(current) == "" {
		return "Введите текущий пароль"
	}
	if len(next) < 8 {
		return "Новый пароль должен быть не короче 8 символов"
	}
	if next == current {
		return "Новый пароль должен отличаться от текущего"
	}
	return ""
}

// changePassword меняет пароль текущего пользователя (FR1, NFR6).
func (a *App) changePassword(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	var in passwordChangeIn
	if !decode(w, r, &in) {
		return
	}
	if msg := validatePasswordChange(in.CurrentPassword, in.NewPassword); msg != "" {
		httpx.Error(w, http.StatusBadRequest, msg)
		return
	}

	var hash string
	if err := a.db.Pool.QueryRow(r.Context(),
		`SELECT password_hash FROM users WHERE id=$1`, id).Scan(&hash); err != nil {
		httpx.Error(w, http.StatusNotFound, "Пользователь не найден")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.CurrentPassword)) != nil {
		httpx.Error(w, http.StatusForbidden, "Неверный текущий пароль")
		return
	}
	newHash, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Ошибка обработки пароля")
		return
	}
	if _, err := a.db.Pool.Exec(r.Context(),
		`UPDATE users SET password_hash=$1 WHERE id=$2`, string(newHash), id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось изменить пароль")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// deleteAccount удаляет аккаунт и все связанные данные (FR1, NFR6).
// Пароль подтверждает необратимое действие.
func (a *App) deleteAccount(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	var in struct {
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.Password) == "" {
		httpx.Error(w, http.StatusBadRequest, "Введите пароль для подтверждения")
		return
	}

	var hash string
	if err := a.db.Pool.QueryRow(r.Context(),
		`SELECT password_hash FROM users WHERE id=$1`, id).Scan(&hash); err != nil {
		httpx.Error(w, http.StatusNotFound, "Пользователь не найден")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		httpx.Error(w, http.StatusForbidden, "Неверный пароль")
		return
	}

	if _, err := a.db.Pool.Exec(r.Context(),
		`DELETE FROM users WHERE id=$1`, id); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось удалить аккаунт")
		return
	}
	if err := a.store.DeleteUser(id); err != nil {
		log.Printf("delete account files user=%d: %v", id, err)
	}

	a.clearSession(w, r)
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// exportAccount отдаёт все данные пользователя одним JSON-файлом.
func (a *App) exportAccount(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	user, err := a.userPayload(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось загрузить пользователя")
		return
	}
	pc, err := a.buildPatientContext(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось собрать данные")
		return
	}

	indicators, err := a.exportIndicators(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось выгрузить показатели")
		return
	}
	recommendations, err := a.exportRecommendations(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось выгрузить рекомендации")
		return
	}
	documents, err := a.exportDocuments(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось выгрузить документы")
		return
	}
	consents, err := a.exportConsents(r, id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось выгрузить согласия")
		return
	}

	w.Header().Set("Content-Disposition", `attachment; filename="ai-med-export.json"`)
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, http.StatusOK, map[string]any{
		"exported_at":     time.Now().Format(time.RFC3339),
		"user":            user,
		"profile":         pc.Profile,
		"diagnoses":       pc.Diagnoses,
		"medications":     pc.Medications,
		"measurements":    pc.Measurements,
		"indicators":      indicators,
		"recommendations": recommendations,
		"documents":       documents,
		"consents":        consents,
	})
}

func (a *App) exportIndicators(r *http.Request, id int) ([]map[string]any, error) {
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT id, COALESCE(code,''), name, COALESCE(value,''), COALESCE(unit,''),
		        COALESCE(reference_range,''), test_date, source, verification_status,
		        confidence, updated_at
		 FROM lab_indicators
		 WHERE user_id=$1 AND verification_status IN ('confirmed','manual')
		 ORDER BY test_date DESC NULLS LAST, id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanIndicatorRows(rows), nil
}

func (a *App) exportRecommendations(r *http.Request, id int) ([]map[string]any, error) {
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT id, text, recommendation_date, COALESCE(specialty,''),
		        control_date, status
		 FROM doctor_recommendations WHERE user_id=$1
		 ORDER BY recommendation_date DESC, id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var recID int
		var text, specialty, status string
		var recDate time.Time
		var control *time.Time
		if err := rows.Scan(&recID, &text, &recDate, &specialty, &control, &status); err != nil {
			return nil, err
		}
		var controlDate any
		if control != nil {
			controlDate = control.Format("2006-01-02")
		}
		items = append(items, map[string]any{
			"id":                  recID,
			"text":                text,
			"recommendation_date": recDate.Format("2006-01-02"),
			"specialty":           specialty,
			"control_date":        controlDate,
			"status":              status,
		})
	}
	return items, rows.Err()
}

func (a *App) exportDocuments(r *http.Request, id int) ([]documentJSON, error) {
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT `+documentColumns+` FROM lab_documents
		 WHERE user_id=$1 ORDER BY uploaded_at DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]documentJSON, 0)
	for rows.Next() {
		d, err := a.scanDocument(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (a *App) exportConsents(r *http.Request, id int) ([]map[string]any, error) {
	rows, err := a.db.Pool.Query(r.Context(),
		`SELECT version, accepted_at FROM consents
		 WHERE user_id=$1 ORDER BY accepted_at DESC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]map[string]any, 0)
	for rows.Next() {
		var version string
		var accepted time.Time
		if err := rows.Scan(&version, &accepted); err != nil {
			return nil, err
		}
		items = append(items, map[string]any{
			"version":     version,
			"accepted_at": accepted,
		})
	}
	return items, rows.Err()
}
