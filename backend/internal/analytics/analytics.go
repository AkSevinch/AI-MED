// Package analytics пишет обезличенные события использования.
// События не содержат медицинских значений, текста вопросов и email.
package analytics

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Имена событий, на которые опираются метрики G-1/G-2.
const (
	EventConsentAccepted       = "consent_accepted"
	EventDocumentUploaded      = "document_uploaded"
	EventIndicatorsConfirmed   = "indicators_confirmed"
	EventSummaryViewed         = "summary_viewed"
	EventOverviewGenerated     = "overview_generated"
	EventChatQuestion          = "chat_question"
	EventDoctorSummaryExported = "doctor_summary_exported"
)

var allowedEvents = map[string]bool{
	EventConsentAccepted:       true,
	EventDocumentUploaded:      true,
	EventIndicatorsConfirmed:   true,
	EventSummaryViewed:         true,
	EventOverviewGenerated:     true,
	EventChatQuestion:          true,
	EventDoctorSummaryExported: true,
}

// allowedProps — закрытый список безопасных свойств.
var allowedProps = map[string]bool{
	"mime":       true,
	"source":     true,
	"version":    true,
	"count":      true,
	"indicators": true,
	"empty":      true,
	"red_flag":   true,
}

// ValidEvent сообщает, разрешено ли имя события.
func ValidEvent(name string) bool { return allowedEvents[name] }

// Sanitize оставляет только разрешённые скалярные свойства.
func Sanitize(props map[string]any) map[string]any {
	out := make(map[string]any, len(props))
	for key, value := range props {
		if !allowedProps[key] {
			continue
		}
		switch v := value.(type) {
		case string:
			if len(v) > 64 {
				v = v[:64]
			}
			out[key] = v
		case int:
			out[key] = v
		case int64:
			out[key] = v
		case bool:
			out[key] = v
		}
	}
	return out
}

// Track записывает событие best-effort: ошибка не должна ломать запрос.
func Track(ctx context.Context, pool *pgxpool.Pool, userID int, name string, props map[string]any) error {
	if pool == nil {
		return nil
	}
	if !ValidEvent(name) {
		return fmt.Errorf("analytics: unknown event %q", name)
	}
	raw, err := json.Marshal(Sanitize(props))
	if err != nil {
		return fmt.Errorf("analytics: marshal props: %w", err)
	}
	var uid any
	if userID > 0 {
		uid = userID
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO analytics_events (user_id, name, props) VALUES ($1, $2, $3)`,
		uid, name, raw); err != nil {
		log.Printf("analytics: track %s: %v", name, err)
		return err
	}
	return nil
}
