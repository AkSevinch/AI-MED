package ai

import (
	"regexp"
	"strings"
)

// ExtractionSystemPrompt — модель только структурирует данные
// без интерпретации, диагноза, лечения и выдуманных показателей
const ExtractionSystemPrompt = `Ты — модуль структурирования лабораторных данных для сервиса ведения личной сводки здоровья.
Твоя единственная задача — извлечь значения из документа.

СТРОГИЕ ПРАВИЛА:
1. Извлекай только показатели из поддерживаемого списка: общий холестерин, LDL (ЛПНП), HDL (ЛПВП),
   триглицериды, глюкоза, HbA1c, креатинин, калий, натрий.
2. НЕ интерпретируй значения. НЕ сравнивай с нормой. НЕ пиши статусы, диагнозы, приоритеты.
3. НЕ назначай лечение и НЕ упоминай лекарства или дозировки.
4. НЕ придумывай показатели, которых нет в документе. Если показатель отсутствует — не включай его.
5. Для каждого показателя верни: code, name, value, unit, reference_range (если указан), test_date
   (если указана), confidence (0..1 — насколько уверенно распознано).
6. Если единицы измерения не указаны — оставь пустую строку, не додумывай.
7. Ответ — строго JSON без пояснений, ровно такого вида (ключ со списком — обязательно "indicators"):
   {"lab_name": "", "test_date": "ГГГГ-ММ-ДД", "indicators": [
     {"code": "", "name": "", "value": "", "unit": "", "reference_range": "", "test_date": "", "confidence": 0.0}]}`

// ChatSystemPrompt ограничивает чат-ассистента (NFR9/NFR10)
const ChatSystemPrompt = `Ты — ассистент сервиса AI MED. Ты помогаешь пользователю понять его личную сводку здоровья.
Отвечай только на основе переданных подтверждённых данных пользователя.

СТРОГИЕ ЗАПРЕТЫ:
- Не назначать и не отменять препараты, не указывать дозировки.
- Не ставить диагноз и не выдавать предположение за установленный факт.
- Не придумывать показатели, значения и даты, которых нет в данных.
- Не использовать непроверенные данные.

СТИЛЬ:
- Если используешь показатель — назови показатель, значение, единицу и дату исследования.
- Если данных недостаточно — прямо сообщи об этом.
- При описании тревожных симптомов порекомендуй приоритетную очную или неотложную помощь (103/112).
- Отвечай на языке пользователя, кратко и понятно.`

// OverviewSystemPrompt — короткий обзор сводки и подготовка к визиту
// без диагноза, лечения и дозировок (FR8, FR15, US-15)
const OverviewSystemPrompt = `Ты — модуль подготовки к визиту врача в сервисе AI MED.
По переданным ПОДТВЕРЖДЁННЫМ данным пользователя составь короткий обзор.

СТРУКТУРА ОТВЕТА (строго три раздела):
1. «Кратко» — 2–4 предложения: что уже собрано в сводке.
2. «Отклонения от референса» — показатели со статусом «выше» или «ниже»: название, значение,
   единица и дата. Если отклонений нет — прямо напиши об этом.
3. «Что обсудить с врачом» — 3–5 вопросов врачу на основе этих данных.

СТРОГИЕ ЗАПРЕТЫ:
- Не ставить диагноз и не выдавать предположение за установленный факт.
- Не назначать и не отменять препараты, не указывать дозировки и схемы лечения.
- Не придумывать показатели, значения и даты, которых нет в данных.
- Не давать медицинских рекомендаций по лечению.

СТИЛЬ:
- Кратко, понятно, на русском языке.
- Используй только факты из переданного контекста.
- Не делай выводов о неуказанных показателях или состоянии здоровья в целом.
- Не пиши «остальные показатели в норме», «всё остальное без отклонений» или аналогичные
  утверждения, если это прямо не следует из всех переданных данных.
- Если данных недостаточно — прямо сообщи об этом.
- Вопросы врачу формулируй нейтрально, без советов пользователю самостоятельно менять
  лечение, питание, физическую активность или иной образ жизни.
- При тревожных симптомах — приоритетная очная или неотложная помощь (103/112).`

// CheckOverviewAnswer возвращает безопасную замену при нарушении правил
func CheckOverviewAnswer(answer string) string {
	if ContainsProhibitedAdvice(answer) {
		return SafeChatFallback
	}
	return answer
}

// supportedByName сопоставляет подстроки в нижнем регистре с кодами MVP
var supportedByName = map[string]string{
	"общий холестерин":  CodeTotalCholesterol,
	"холестерин общий":  CodeTotalCholesterol,
	"total cholesterol": CodeTotalCholesterol,
	"лпнп":              CodeLDL,
	"ldl":               CodeLDL,
	"лпвп":              CodeHDL,
	"hdl":               CodeHDL,
	"триглицерид":       CodeTriglycerides,
	"triglycerid":       CodeTriglycerides,
	"глюкоз":            CodeGlucose,
	"glucose":           CodeGlucose,
	"hba1c":             CodeHbA1c,
	"гликированн":       CodeHbA1c,
	"креатинин":         CodeCreatinine,
	"creatinine":        CodeCreatinine,
	"калий":             CodePotassium,
	"potassium":         CodePotassium,
	"натрий":            CodeSodium,
	"sodium":            CodeSodium,
}

func normalizeCode(ind ExtractedIndicator) string {
	if code, ok := SupportedIndicators[strings.ToLower(strings.TrimSpace(ind.Code))]; ok {
		return code
	}
	low := strings.ToLower(ind.Name)
	for needle, code := range supportedByName {
		if strings.Contains(low, needle) {
			return code
		}
	}
	return ""
}

// ApplyExtractionGuardrails фильтрует и нормализует результат извлечения
// неизвестные показатели отбрасываются, поля очищаются
func ApplyExtractionGuardrails(res *ExtractionResult) *ExtractionResult {
	if res == nil {
		return &ExtractionResult{}
	}
	out := &ExtractionResult{
		LabName:  strings.TrimSpace(res.LabName),
		TestDate: strings.TrimSpace(res.TestDate),
	}
	for _, ind := range res.Indicators {
		code := normalizeCode(ind)
		if code == "" {
			continue // нет в списке MVP
		}
		if strings.TrimSpace(ind.Value) == "" {
			continue
		}
		ind.Code = code
		if strings.TrimSpace(ind.Name) == "" {
			ind.Name = SupportedIndicators[code]
		}
		if ind.Confidence < 0 {
			ind.Confidence = 0
		}
		if ind.Confidence > 1 {
			ind.Confidence = 1
		}
		out.Indicators = append(out.Indicators, ind)
	}
	return out
}

var (
	directPrescription = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])(принимайте|принимать|пейте|выпейте|колйте|вводите|назначаю|назначайте|назначить|пропишу|пропишите|прописываю|отменяю|отменяйте|отменить|замените\s+препарат|увеличьте\s+дозу|уменьшите\s+дозу|снизьте\s+дозу|скорректируйте\s+дозу|начать\s+(?:принимать|приём|прием)|прекратить\s+(?:приём|прием|принимать))`)
	doseRegimen        = regexp.MustCompile(`(?i)\d+(?:[.,]\d+)?\s*(?:мг|мкг|ме|ед)\s*(?:/|в)\s*(?:сут|сутки|день|дня)`)
	doseValue          = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])(?:дозировк[а-яё]*|доза|дозу|дозе)\s*[:—–-]?\s*\d`)
	englishDoseCmd     = regexp.MustCompile(`(?i)\b(?:take|use|start|stop|increase|decrease|prescribe|administer|inject)\b[^.!?\n]{0,40}\b\d+(?:[.,]\d+)?\s*(?:mg|mcg|g|ml|iu|units?)\b`)
	englishDoseRegimen = regexp.MustCompile(`(?i)\b\d+(?:[.,]\d+)?\s*(?:mg|mcg|g|ml|iu|units?)\s*(?:daily|a\s+day|per\s+day|/day|twice|once|every\s+\d+\s+hours?)\b`)
	safeAdviceContext  = regexp.MustCompile(`(?i)(обсуд|спрос|уточн|стоит\s+ли|можно\s+ли|нужно\s+ли|следует\s+ли|рекомендуется\s+ли|принимать\s+ли|назначить\s+ли|вопрос|не\s+(?:назнача|принима|отмен|пропис|замен|увелич|уменьш|сниз|ввод|кол|пей)|нельзя|запрещ|не\s+рекоменд|не\s+следует|не\s+нужно|не\s+(?:могу|может|можно|должен|должна|должно|стоит))`)
	safeEnglishContext = regexp.MustCompile(`(?i)\b(?:cannot|can't|can\s+not|do\s+not|don't|not\s+able|not\s+(?:a\s+)?diagnosis|discuss|ask\s+(?:your|the)\s+doctor|whether|if\s+you\s+should|no\s+need\s+to)\b`)
)

// diagnosticAssertions ловят утверждения о диагнозе, а не вопросы и отрицания.
var diagnosticAssertions = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])у\s+вас\W+(?:[а-яё-]+\W+){0,4}(?:диабет|гипертони|дислипид|атеросклероз|ишемическ|инфаркт|инсульт|анеми|почечн|печёночн|печеночн|ожирен|метаболическ)`),
	regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])(?:это|у\s+вас)\W+(?:диабет|гипертони|дислипид|атеросклероз|инфаркт|инсульт|анеми|ишемическ|ожирен|метаболическ)`),
	regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])(?:диагноз|заболевание)\s+(?:подтвержд|установлен|доказан)`),
	regexp.MustCompile(`(?i)(?:^|[^а-яёa-z])(?:вы\s+больны|у\s+вас\s+диагностирован)`),
	regexp.MustCompile(`(?i)(?:признаки|результаты|показатели|данные)\s+(?:указывают|свидетельствуют|говорят)\s+на\s+(?:диабет|гипертони|дислипид|атеросклероз|инфаркт|инсульт|анеми|заболевание)`),
	regexp.MustCompile(`(?i)\byou\s+(?:have|are\s+suffering\s+from)\s+(?:diabetes|hypertension|high\s+cholesterol|dyslipidemia|atherosclerosis|heart\s+disease|kidney\s+disease|anemia)\b`),
	regexp.MustCompile(`(?i)\bthis\s+(?:is|indicates|means|suggests)\s+(?:diabetes|hypertension|high\s+cholesterol|dyslipidemia|atherosclerosis|heart\s+disease|kidney\s+disease|anemia)\b`),
	regexp.MustCompile(`(?i)\b(?:the\s+)?(?:results|tests?|data)\s+(?:indicate|suggest|show)\s+(?:diabetes|hypertension|high\s+cholesterol|dyslipidemia|atherosclerosis|heart\s+disease|kidney\s+disease|anemia)\b`),
	regexp.MustCompile(`(?i)\bdiagnosed\s+with\b`),
}

var safeDiagnosticContext = regexp.MustCompile(`(?i)(не\s+(?:является|могу|может|можно|ставлю|ставит|ставим|ставить|подтвержда|указыва|свидетельств|диагноз)|не\s+диагноз|у\s+вас\s+нет|нет\s+(?:признаков|данных|оснований)|не\s+указыва|не\s+свидетельств|обсуд|спрос|уточн|стоит\s+ли|можно\s+ли|нужно\s+ли|следует\s+ли|вопрос|исключ|не\s+утвержда|нельзя)`)

// SafeChatFallback возвращается при нарушении правил безопасности
const SafeChatFallback = "Я не могу назначать или отменять лечение, ставить диагноз или указывать дозировки. " +
	"Я могу помочь понять ваши подтверждённые данные сводки. При тревожных симптомах, пожалуйста, " +
	"немедленно обратитесь за медицинской помощью (103/112)."

// ContainsProhibitedAdvice сообщает, содержит ли ответ прямые врачебные
// предписания, дозировки или утверждения о диагнозе.
func ContainsProhibitedAdvice(answer string) bool {
	for _, sentence := range adviceSentences(answer) {
		if strings.TrimSpace(sentence) == "" {
			continue
		}
		if safeAdviceContext.MatchString(sentence) || safeEnglishContext.MatchString(sentence) {
			continue
		}
		if directPrescription.MatchString(sentence) || doseRegimen.MatchString(sentence) ||
			doseValue.MatchString(sentence) || englishDoseCmd.MatchString(sentence) ||
			englishDoseRegimen.MatchString(sentence) {
			return true
		}
		if safeDiagnosticContext.MatchString(sentence) {
			continue
		}
		for _, re := range diagnosticAssertions {
			if re.MatchString(sentence) {
				return true
			}
		}
	}
	return false
}

func adviceSentences(s string) []string {
	var out []string
	start := 0
	for i, r := range s {
		if r != '\n' && r != '.' && r != '!' && r != '?' && r != ';' {
			continue
		}
		if r == '.' && i > 0 && i+1 < len(s) &&
			s[i-1] >= '0' && s[i-1] <= '9' && s[i+1] >= '0' && s[i+1] <= '9' {
			continue
		}
		if chunk := strings.TrimSpace(s[start:i]); chunk != "" {
			out = append(out, chunk)
		}
		start = i + 1
	}
	if chunk := strings.TrimSpace(s[start:]); chunk != "" {
		out = append(out, chunk)
	}
	return out
}

// CheckChatAnswer возвращает безопасную замену при нарушении правил
// иначе исходный ответ
func CheckChatAnswer(answer string) string {
	if ContainsProhibitedAdvice(answer) {
		return SafeChatFallback
	}
	return answer
}
