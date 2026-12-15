package app

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"ai-med/backend/internal/ai"
	"ai-med/backend/internal/httpx"
)

// --- FR9: ручной ввод показателя ---

type indicatorCatalogItem struct {
	Code           string `json:"code"`
	Name           string `json:"name"`
	Unit           string `json:"unit"`
	ReferenceRange string `json:"reference_range"`
}

// listIndicatorCatalog отдаёт список поддерживаемых показателей
func (a *App) listIndicatorCatalog(w http.ResponseWriter, r *http.Request) {
	items := make([]indicatorCatalogItem, 0, len(ai.SupportedIndicators))
	for code, name := range ai.SupportedIndicators {
		items = append(items, indicatorCatalogItem{
			Code:           code,
			Name:           name,
			Unit:           ai.DefaultUnit[code],
			ReferenceRange: ai.DefaultReference[code],
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	httpx.JSON(w, http.StatusOK, items)
}

// listIndicators отдаёт показатели пользователя; ?source=manual фильтрует ручные
func (a *App) listIndicators(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	query := `SELECT id, COALESCE(code,''), name, COALESCE(value,''), COALESCE(unit,''),
	                 COALESCE(reference_range,''), test_date, source, verification_status,
	                 confidence, updated_at
	          FROM lab_indicators WHERE user_id=$1`
	args := []any{id}
	if src := strings.TrimSpace(r.URL.Query().Get("source")); src != "" {
		query += ` AND source=$2`
		args = append(args, src)
	}
	query += ` ORDER BY test_date DESC NULLS LAST, id DESC`

	rows, err := a.db.Pool.Query(r.Context(), query, args...)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось загрузить показатели")
		return
	}
	defer rows.Close()
	httpx.JSON(w, http.StatusOK, scanIndicatorRows(rows))
}

type createIndicatorIn struct {
	Code           string `json:"code"`
	Value          string `json:"value"`
	Unit           string `json:"unit"`
	ReferenceRange string `json:"reference_range"`
	TestDate       string `json:"test_date"`
}

// createIndicator добавляет показатель, введённый пользователем вручную (FR9)
func (a *App) createIndicator(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	var in createIndicatorIn
	if !decode(w, r, &in) {
		return
	}
	in.Code = strings.TrimSpace(in.Code)
	in.Value = strings.TrimSpace(in.Value)
	in.Unit = strings.TrimSpace(in.Unit)
	in.TestDate = strings.TrimSpace(in.TestDate)
	in.ReferenceRange = strings.TrimSpace(in.ReferenceRange)

	name, ok := ai.SupportedIndicators[in.Code]
	if !ok {
		httpx.Error(w, http.StatusBadRequest, "Неподдерживаемый показатель")
		return
	}
	if in.Value == "" {
		httpx.Error(w, http.StatusBadRequest, "Значение обязательно")
		return
	}
	if _, err := time.Parse("2006-01-02", in.TestDate); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Некорректная дата анализа")
		return
	}
	if in.Unit == "" {
		in.Unit = ai.DefaultUnit[in.Code]
	}
	var ref any
	if in.ReferenceRange != "" {
		ref = in.ReferenceRange
	}

	var newID int
	if err := a.db.Pool.QueryRow(r.Context(),
		`INSERT INTO lab_indicators
		    (user_id, document_id, code, name, value, unit, reference_range,
		     test_date, source, verification_status)
		 VALUES ($1, NULL, $2, $3, $4, $5, $6, $7, 'manual', 'manual')
		 RETURNING id`,
		id, in.Code, name, in.Value, in.Unit, ref, in.TestDate,
	).Scan(&newID); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось сохранить показатель")
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"id": newID, "code": in.Code, "name": name, "value": in.Value,
		"unit": in.Unit, "reference_range": ref, "test_date": in.TestDate,
		"source": "manual", "verification_status": "manual",
	})
}
