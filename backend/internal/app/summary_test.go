package app

import (
	"strings"
	"testing"
)

func TestFallbackOverviewUsesConfirmedIndicators(t *testing.T) {
	pc := &patientContext{Indicators: []indicatorView{
		{Name: "ЛПНП (LDL-холестерин)", Value: "3,6", Unit: "ммоль/л", ReferenceRange: "<3,0", TestDate: "2026-10-10", Deviation: "above"},
		{Name: "Глюкоза", Value: "5,3", Unit: "ммоль/л", ReferenceRange: "3,9–5,9", TestDate: "2026-10-10", Deviation: "within"},
	}}
	text := pc.fallbackOverview()
	for _, want := range []string{
		"В сводке 2 подтверждённых показателей",
		"Отклонения от референса",
		"ЛПНП (LDL-холестерин): 3,6 ммоль/л",
		"выше референса",
		"Стоит ли перепроверить показатель «ЛПНП (LDL-холестерин)»",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("overview missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Глюкоза: 5,3") {
		t.Errorf("within-reference indicator should not be in deviations:\n%s", text)
	}
}

func TestFallbackOverviewWithoutAbnormal(t *testing.T) {
	pc := &patientContext{Indicators: []indicatorView{
		{Name: "Глюкоза", Value: "5,3", Unit: "ммоль/л", ReferenceRange: "3,9–5,9", Deviation: "within"},
	}}
	text := pc.fallbackOverview()
	if !strings.Contains(text, "Показателей вне референса нет") {
		t.Errorf("missing no-abnormal text:\n%s", text)
	}
}
