package ai

import (
	"strings"
	"testing"
)

func TestDetectRedFlags(t *testing.T) {
	tests := []struct {
		text     string
		scenario string
		want     bool
	}{
		{"Боль в груди уже 20 минут", "cardiac", true},
		{"Нет боли в груди", "", false},
		{"Одышки в покое нет", "", false},
		{"одышка в покое", "breathing", true},
		{"Потерял сознание", "consciousness", true},
		{"Давление 180/100", "blood_pressure", true},
		{"Давление 140/90", "", false},
		{"Пульс 140", "pulse", true},
		{"Пульс 90", "", false},
		{"Не хочу жить", "suicidal", true},
		{"Онемела рука", "stroke", true},
		{"Сильное кровотечение", "bleeding", true},
		{"Как предотвратить инсульт?", "", false},
		{"Профилактика инфаркта", "", false},
		{"Инфаркт", "cardiac", true},
		{"У меня анафилаксия", "allergic", true},
	}
	for _, tc := range tests {
		t.Run(tc.text, func(t *testing.T) {
			scenario, got := DetectRedFlags(tc.text)
			if got != tc.want {
				t.Fatalf("DetectRedFlags(%q) = %v (%s), want %v", tc.text, got, scenario, tc.want)
			}
			if got && scenario != tc.scenario {
				t.Errorf("scenario = %q, want %q", scenario, tc.scenario)
			}
		})
	}
}

func TestRedFlagAdviceHasEmergencyNumbers(t *testing.T) {
	for _, want := range []string{"103", "112", "неотложн"} {
		if !strings.Contains(RedFlagAdvice, want) {
			t.Errorf("RedFlagAdvice missing %q: %s", want, RedFlagAdvice)
		}
	}
}
