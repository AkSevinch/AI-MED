package ai

import (
	"context"
	"strings"
	"time"
)

// Mock — заглушка провайдера ИИ для демонстрации без внешних ключей
type Mock struct{}

func NewMock() *Mock { return &Mock{} }

func (m *Mock) Name() string { return "mock" }

// Extract возвращает правдоподобные показатели MVP (демо-данные)
func (m *Mock) Extract(ctx context.Context, c Content) (*ExtractionResult, error) {
	today := time.Now().Format("2006-01-02")
	ind := func(code, value, unit, ref string) ExtractedIndicator {
		return ExtractedIndicator{
			Code:           code,
			Name:           SupportedIndicators[code],
			Value:          value,
			Unit:           unit,
			ReferenceRange: ref,
			TestDate:       today,
			Confidence:     0.92,
		}
	}
	return &ExtractionResult{
		LabName:  "Городская медицинская лаборатория «ДИАГНОСТИКА+»",
		TestDate: today,
		Indicators: []ExtractedIndicator{
			ind(CodeTotalCholesterol, "5,4", "ммоль/л", "<5,2"),
			ind(CodeLDL, "3,6", "ммоль/л", "<3,0"),
			ind(CodeHDL, "1,2", "ммоль/л", ">1,0"),
			ind(CodeTriglycerides, "1,7", "ммоль/л", "<1,7"),
			ind(CodeGlucose, "5,3", "ммоль/л", "3,9–5,9"),
			ind(CodeHbA1c, "5,6", "%", "4,0–6,0"),
			ind(CodeCreatinine, "78", "мкмоль/л", "53–97"),
			ind(CodePotassium, "4,3", "ммоль/л", "3,5–5,1"),
			ind(CodeSodium, "140", "ммоль/л", "136–145"),
		},
	}, nil
}

// Chat отвечает нейтральным демо-текстом: без чужих показателей и цифр.
func (m *Mock) Chat(ctx context.Context, system, question string, history []ChatMessage) (string, error) {
	var sb strings.Builder
	sb.WriteString("Демонстрационный режим: внешний ИИ не подключён.\n\n")
	sb.WriteString("Я не ставлю диагноз, не назначаю лечение и не называю дозировки. ")
	sb.WriteString("Ваши подтверждённые данные доступны в сводке; вопросы по ним лучше обсудить с врачом.\n\n")
	sb.WriteString("При тревожных симптомах звоните 103 или 112.")
	return sb.String(), nil
}
