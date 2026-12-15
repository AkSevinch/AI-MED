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

func TestClassifyDeviation(t *testing.T) {
	tests := []struct {
		name  string
		value string
		ref   string
		want  string
	}{
		{"lower not less below", "3,0", "не менее 3,5", "below"},
		{"lower not less within", "3,6", "не менее 3,5", "within"},
		{"upper not more above", "5,4", "не более 5,2", "above"},
		{"upper not more boundary", "5,2", "не более 5,2", "within"},
		{"ge within", "1,2", "≥ 1,0", "within"},
		{"le above", "5,4", "≤5,2", "above"},
		{"range within", "5,3", "3,9–5,9", "within"},
		{"range below", "3,8", "3,9 – 5,9", "below"},
		{"range above", "6,0", "3,9—5,9", "above"},
		{"spaced range", "58", "53 - 97", "within"},
		{"gt below", "0,8", ">1,0", "below"},
		{"gt boundary", "1,0", ">1,0", "within"},
		{"from lower below", "3,0", "от 3,5", "below"},
		{"up to upper above", "6,0", "до 5,2", "above"},
		{"single number unknown", "5,2", "5,2", "unknown"},
		{"empty ref unknown", "5,2", "", "unknown"},
		{"unparsable value", "abc", "3,9–5,9", "unknown"},
		{"english less than", "5,4", "<5.2", "above"},
		{"and more", "1,2", "1,0 и более", "within"},
		{"and less above", "1,8", "1,7 и менее", "above"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyDeviation(tc.value, tc.ref); got != tc.want {
				t.Errorf("classifyDeviation(%q, %q) = %q, want %q", tc.value, tc.ref, got, tc.want)
			}
		})
	}
}

func TestClassifyDeviationFixture(t *testing.T) {
	// Значения и референсы из lab_test_ocr.pdf: только один показатель выше.
	tests := []struct {
		name  string
		value string
		ref   string
		want  string
	}{
		{"total cholesterol", "5,4", "<5,2", "above"},
		{"ldl", "3,6", "<3,0", "above"},
		{"hdl", "1,2", ">1,0", "within"},
		{"triglycerides boundary", "1,7", "<1,7", "within"},
		{"glucose", "5,3", "3,9–5,9", "within"},
		{"hba1c", "5,6", "4,0–6,0", "within"},
		{"creatinine", "78", "53–97", "within"},
		{"potassium", "4,3", "3,5–5,1", "within"},
		{"sodium", "140", "136–145", "within"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := classifyDeviation(tc.value, tc.ref); got != tc.want {
				t.Errorf("classifyDeviation(%q, %q) = %q, want %q", tc.value, tc.ref, got, tc.want)
			}
		})
	}
}

func TestClassifyDeviationWithoutReference(t *testing.T) {
	if got := classifyDeviation("5,3", ""); got != "unknown" {
		t.Errorf("empty reference = %q, want unknown", got)
	}
}
