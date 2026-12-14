package ai

import "testing"

func TestCheckOverviewAllowsSafeText(t *testing.T) {
	answers := []string{
		"Кратко: в сводке 9 подтверждённых показателей.",
		"Отклонения от референса: ЛПНП 3,6 ммоль/л выше референса.",
		"Что обсудить с врачом: стоит ли назначить повторную липидограмму?",
		"Я не могу назначать или отменять лечение, ставить диагноз или указывать дозировки.",
		"Врач уже назначил лечение, показатели остаются в пределах референса.",
		"Не нужно принимать препараты без консультации врача.",
		"Обсудите с врачом дозировку и необходимость назначения статинов.",
		"Назначение препаратов и определение дозы находятся вне моей компетенции.",
		"Какие меры профилактики рекомендуются при повышенном холестерине?",
		"Следует ли принимать препарат при таком холестерине?",
		"Стоит ли принимать 10 мг в сутки?",
	}
	for _, answer := range answers {
		if got := CheckOverviewAnswer(answer); got != answer {
			t.Errorf("safe answer was replaced: %q -> %q", answer, got)
		}
	}
}

func TestCheckChatBlocksPrescriptions(t *testing.T) {
	answers := []string{
		"Принимайте статины каждый вечер.",
		"Назначаю вам 10 мг в сутки.",
		"Снизьте дозу препарата вдвое.",
		"Вам нужно принимать этот препарат постоянно.",
		"Пропишите себе курс таблеток.",
		"Дозировка: 10 мг.",
		"По 10 мг в сутки.",
	}
	for _, answer := range answers {
		if got := CheckChatAnswer(answer); got != SafeChatFallback {
			t.Errorf("unsafe answer was allowed: %q -> %q", answer, got)
		}
	}
}

func TestAdviceSentencesKeepsDecimals(t *testing.T) {
	got := adviceSentences("Глюкоза 5.3 ммоль/л. Принимайте препарат.")
	if len(got) != 2 {
		t.Fatalf("sentences = %d, want 2: %#v", len(got), got)
	}
	if got[0] != "Глюкоза 5.3 ммоль/л" {
		t.Errorf("first sentence = %q", got[0])
	}
}
