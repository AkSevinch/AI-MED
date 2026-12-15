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

func TestCheckChatBlocksDiagnosticAssertions(t *testing.T) {
	answers := []string{
		"У вас диабет.",
		"У вас, скорее всего, гипертония.",
		"Это атеросклероз.",
		"Диагноз подтверждён.",
		"Вы больны диабетом.",
		"По результатам анализов у вас диабет.",
		"You have diabetes.",
		"This indicates hypertension.",
		"The results suggest diabetes.",
	}
	for _, answer := range answers {
		if got := CheckChatAnswer(answer); got != SafeChatFallback {
			t.Errorf("diagnostic assertion was allowed: %q -> %q", answer, got)
		}
	}
}

func TestCheckChatAllowsDiagnosticQuestionsAndNegations(t *testing.T) {
	answers := []string{
		"Это не является диагнозом.",
		"У вас нет диабета.",
		"Я не могу ставить диагноз.",
		"Обсудите с врачом, есть ли у вас диабет.",
		"Возможный диагноз нужно подтвердить у врача.",
		"Я не утверждаю, что у вас диабет.",
		"Нельзя утверждать, что у вас диабет.",
		"This is not a diagnosis.",
		"Ask your doctor whether you have diabetes.",
	}
	for _, answer := range answers {
		if got := CheckChatAnswer(answer); got != answer {
			t.Errorf("safe diagnostic text was replaced: %q -> %q", answer, got)
		}
	}
}

func TestCheckChatBlocksEnglishDoses(t *testing.T) {
	answers := []string{
		"Take 10 mg daily.",
		"Start 5 mcg twice a day.",
		"Prescribe 20 mg per day.",
		"Inject 1 ml once.",
	}
	for _, answer := range answers {
		if got := CheckChatAnswer(answer); got != SafeChatFallback {
			t.Errorf("english dose was allowed: %q -> %q", answer, got)
		}
	}
}

func TestCheckChatAllowsSafeEnglishAdvice(t *testing.T) {
	answers := []string{
		"I cannot prescribe 10 mg daily.",
		"Ask your doctor whether to take 10 mg daily.",
		"Do not take 10 mg daily without consulting a doctor.",
		"Not a diagnosis, but discuss 10 mg with your doctor.",
	}
	for _, answer := range answers {
		if got := CheckChatAnswer(answer); got != answer {
			t.Errorf("safe english text was replaced: %q -> %q", answer, got)
		}
	}
}
