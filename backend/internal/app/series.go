package app

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"ai-med/backend/internal/httpx"
)

// --- FR11: ряды значений для динамики ---

type seriesPoint struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type valueSeries struct {
	Name   string        `json:"name"`
	Unit   string        `json:"unit"`
	Points []seriesPoint `json:"points"`
}

// numericValue приводит строковое значение к float64 (запятая → точка);
// false, если значение не является числом
func numericValue(s string) (float64, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' && r != '-' {
			return 0, false
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// indicatorSeries строит ряды по показателям.
// Группировка по паре «название + единица» — разные единицы не смешиваются.
func (a *App) indicatorSeries(ctx context.Context, userID int) ([]valueSeries, error) {
	rows, err := a.db.Pool.Query(ctx,
		`SELECT name, COALESCE(unit,''), COALESCE(value,''), test_date
		 FROM lab_indicators
		 WHERE user_id=$1
		   AND verification_status IN ('confirmed','manual')
		   AND test_date IS NOT NULL
		   AND value ~ '^[0-9]+([.,][0-9]+)?$'
		 ORDER BY test_date ASC, id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := map[string]*valueSeries{}
	order := make([]string, 0)
	for rows.Next() {
		var name, unit, raw string
		var date time.Time
		if err := rows.Scan(&name, &unit, &raw, &date); err != nil {
			continue
		}
		v, ok := numericValue(raw)
		if !ok {
			continue
		}
		key := name + "\x00" + unit
		s, exists := groups[key]
		if !exists {
			s = &valueSeries{Name: name, Unit: unit, Points: []seriesPoint{}}
			groups[key] = s
			order = append(order, key)
		}
		s.Points = append(s.Points, seriesPoint{
			Date:  date.Format("2006-01-02"),
			Value: v,
		})
	}
	out := make([]valueSeries, 0, len(order))
	for _, k := range order {
		out = append(out, *groups[k])
	}
	return out, nil
}

// pressureSeries строит ряды давления и пульса из домашних измерений
func (a *App) pressureSeries(ctx context.Context, userID int) ([]valueSeries, error) {
	rows, err := a.db.Pool.Query(ctx,
		`SELECT kind, systolic, diastolic, pulse, measured_at
		 FROM measurements
		 WHERE user_id=$1 AND kind IN ('pressure','pulse')
		 ORDER BY measured_at ASC, id ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sys := valueSeries{Name: "Систолическое давление", Unit: "мм рт. ст.", Points: []seriesPoint{}}
	dia := valueSeries{Name: "Диастолическое давление", Unit: "мм рт. ст.", Points: []seriesPoint{}}
	pul := valueSeries{Name: "Пульс", Unit: "уд/мин", Points: []seriesPoint{}}

	for rows.Next() {
		var kind string
		var sysV, diaV, pulV *int
		var at time.Time
		if err := rows.Scan(&kind, &sysV, &diaV, &pulV, &at); err != nil {
			continue
		}
		d := at.Format("2006-01-02")
		if sysV != nil {
			sys.Points = append(sys.Points, seriesPoint{Date: d, Value: float64(*sysV)})
		}
		if diaV != nil {
			dia.Points = append(dia.Points, seriesPoint{Date: d, Value: float64(*diaV)})
		}
		if pulV != nil {
			pul.Points = append(pul.Points, seriesPoint{Date: d, Value: float64(*pulV)})
		}
	}
	out := make([]valueSeries, 0, 3)
	for _, s := range []valueSeries{sys, dia, pul} {
		if len(s.Points) > 0 {
			out = append(out, s)
		}
	}
	return out, nil
}

// getSeries отдаёт ряды показателей и давления для динамики (FR11)
func (a *App) getSeries(w http.ResponseWriter, r *http.Request) {
	id := userIDFrom(r)
	indicators, err := a.indicatorSeries(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось построить ряды показателей")
		return
	}
	pressure, err := a.pressureSeries(r.Context(), id)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "Не удалось построить ряды измерений")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"indicators": indicators,
		"pressure":   pressure,
	})
}
