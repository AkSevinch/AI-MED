package ai

import (
	"context"
	"strings"
	"testing"
)

func TestNewRejectsMockByDefault(t *testing.T) {
	p := New(Options{Provider: "mock"})
	if p.Name() != "unavailable" {
		t.Fatalf("provider = %q, want unavailable", p.Name())
	}
	if _, err := p.Chat(context.Background(), "", "hi", nil); err == nil ||
		!strings.Contains(err.Error(), "ALLOW_MOCK_AI") {
		t.Fatalf("error = %v, want ALLOW_MOCK_AI hint", err)
	}
}

func TestNewAllowsMockWhenOptedIn(t *testing.T) {
	p := New(Options{Provider: "mock", AllowMock: true})
	if p.Name() != "mock" {
		t.Fatalf("provider = %q, want mock", p.Name())
	}
}

func TestMockChatHasNoPatientNumbers(t *testing.T) {
	m := NewMock()
	answer, err := m.Chat(context.Background(), "", "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"3,6", "5,4", "5,3", "140/90", "ммоль", "мкмоль"} {
		if strings.Contains(answer, leak) {
			t.Errorf("mock chat leaks patient data %q: %s", leak, answer)
		}
	}
}
