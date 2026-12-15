package ai

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type unavailable struct{ reason string }

func (u *unavailable) Name() string { return "unavailable" }
func (u *unavailable) Extract(context.Context, Content) (*ExtractionResult, error) {
	return nil, fmt.Errorf("AI provider unavailable: %s", u.reason)
}
func (u *unavailable) Chat(context.Context, string, string, []ChatMessage) (string, error) {
	return "", fmt.Errorf("AI provider unavailable: %s", u.reason)
}

type Options struct {
	Provider string
	// AllowMock разрешает демо-провайдера только при явном ALLOW_MOCK_AI=true.
	AllowMock bool

	GigaChatKey     string
	GigaChatScope   string
	GigaChatModel   string
	GigaChatBaseURL string
	GigaChatAuthURL string
	GigaChatTimeout time.Duration
}

func New(opts Options) Provider {
	switch strings.ToLower(strings.TrimSpace(opts.Provider)) {
	case "mock", "demo":
		if !opts.AllowMock {
			return &unavailable{reason: "mock provider requires ALLOW_MOCK_AI=true"}
		}
		return NewMock()
	case "gigachat", "giga", "sber":
		if strings.TrimSpace(opts.GigaChatKey) == "" {
			return &unavailable{reason: "GIGACHAT_AUTH_KEY is not set"}
		}
		return NewGigaChat(
			opts.GigaChatKey,
			opts.GigaChatScope,
			opts.GigaChatModel,
			opts.GigaChatBaseURL,
			opts.GigaChatAuthURL,
			opts.GigaChatTimeout,
		)
	default:
		return &unavailable{reason: fmt.Sprintf("unknown AI provider %q", opts.Provider)}
	}
}
