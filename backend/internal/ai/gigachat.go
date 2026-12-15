package ai

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

const (
	DefaultGigaChatModel   = "GigaChat-2-Max"
	DefaultGigaChatScope   = "GIGACHAT_API_PERS"
	DefaultGigaChatBaseURL = "https://api.giga.chat/v1"
	DefaultGigaChatAuthURL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
)

type GigaChat struct {
	authKey string
	scope   string
	model   string
	baseURL string
	authURL string
	client  *http.Client
	mu      sync.Mutex
	token   string
	expires time.Time
}

func NewGigaChat(authKey, scope, model, baseURL, authURL string, timeout time.Duration) *GigaChat {
	authKey = strings.TrimSpace(authKey)
	scope = strings.TrimSpace(scope)
	if scope == "" {
		scope = DefaultGigaChatScope
	}
	model = strings.TrimSpace(model)
	if model == "" {
		model = DefaultGigaChatModel
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = DefaultGigaChatBaseURL
	}
	authURL = strings.TrimSpace(authURL)
	if authURL == "" {
		authURL = DefaultGigaChatAuthURL
	}
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	return &GigaChat{
		authKey: authKey,
		scope:   scope,
		model:   model,
		baseURL: baseURL,
		authURL: authURL,
		client:  &http.Client{Timeout: timeout},
	}
}

func (g *GigaChat) Name() string { return "gigachat" }

type gigaError struct {
	Status int
	Body   string
}

func (e *gigaError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("gigachat: HTTP %d", e.Status)
	}
	return fmt.Sprintf("gigachat: HTTP %d: %s", e.Status, e.Body)
}

type gigaTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresAt   int64  `json:"expires_at"`
}

func (g *GigaChat) accessToken(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.token != "" && time.Now().Before(g.expires.Add(-time.Minute)) {
		return g.token, nil
	}
	if g.authKey == "" {
		return "", fmt.Errorf("gigachat: GIGACHAT_AUTH_KEY is not set")
	}

	form := url.Values{}
	form.Set("scope", g.scope)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.authURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Basic "+g.authKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("RqUID", newRqUID())

	resp, err := g.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gigachat auth: %w", err)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", &gigaError{Status: resp.StatusCode, Body: strings.TrimSpace(string(body))}
	}

	var parsed gigaTokenResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("gigachat auth decode: %w", err)
	}
	if parsed.AccessToken == "" {
		return "", fmt.Errorf("gigachat auth: empty access token")
	}

	expires := time.Now().Add(25 * time.Minute)
	if parsed.ExpiresAt > 0 {
		expires = time.UnixMilli(parsed.ExpiresAt)
	}
	g.token = parsed.AccessToken
	g.expires = expires
	return g.token, nil
}

func (g *GigaChat) invalidateToken() {
	g.mu.Lock()
	g.token = ""
	g.expires = time.Time{}
	g.mu.Unlock()
}

func newRqUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]))
}

type gigaMessage struct {
	Role        string   `json:"role"`
	Content     string   `json:"content"`
	Attachments []string `json:"attachments,omitempty"`
}

type gigaResponseFormat struct {
	Type   string         `json:"type"`
	Schema map[string]any `json:"schema,omitempty"`
	Strict bool           `json:"strict,omitempty"`
}

type gigaRequest struct {
	Model          string              `json:"model"`
	Messages       []gigaMessage       `json:"messages"`
	Temperature    float64             `json:"temperature"`
	MaxTokens      int                 `json:"max_tokens,omitempty"`
	ResponseFormat *gigaResponseFormat `json:"response_format,omitempty"`
}

type gigaResponse struct {
	Choices []struct {
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error   *gigaResponseError `json:"error"`
	Message string             `json:"message"`
}

type gigaResponseError struct {
	Message string `json:"message"`
}

func (g *GigaChat) chatCompletion(ctx context.Context, messages []gigaMessage, format *gigaResponseFormat) (string, error) {
	reqBody := gigaRequest{
		Model:          g.model,
		Messages:       messages,
		Temperature:    0,
		MaxTokens:      8192,
		ResponseFormat: format,
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	token, err := g.accessToken(ctx)
	if err != nil {
		return "", err
	}

	backoff := time.Second
	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/chat/completions", bytes.NewReader(raw))
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := g.client.Do(req)
		if err != nil {
			return "", fmt.Errorf("gigachat chat: %w", err)
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized && attempt < 3 {
			g.invalidateToken()
			token, err = g.accessToken(ctx)
			if err != nil {
				return "", err
			}
			continue
		}
		if isRetryableStatus(resp.StatusCode) && attempt < 3 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 2
			continue
		}

		var parsed gigaResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return "", fmt.Errorf("gigachat chat decode (HTTP %d): %w", resp.StatusCode, err)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := strings.TrimSpace(parsed.Message)
			if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
				msg = parsed.Error.Message
			}
			if msg == "" {
				msg = strings.TrimSpace(string(body))
			}
			return "", &gigaError{Status: resp.StatusCode, Body: msg}
		}
		if len(parsed.Choices) == 0 {
			return "", fmt.Errorf("gigachat chat: empty response")
		}
		out := gigaContentText(parsed.Choices[0].Message.Content)
		if strings.TrimSpace(out) == "" {
			return "", fmt.Errorf("gigachat chat: empty message")
		}
		return out, nil
	}
	return "", fmt.Errorf("gigachat chat: request failed")
}

func gigaContentText(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var parts []struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err == nil {
		var sb strings.Builder
		for _, p := range parts {
			sb.WriteString(p.Text)
		}
		return sb.String()
	}
	return ""
}

type gigaFile struct {
	ID      string             `json:"id"`
	Error   *gigaResponseError `json:"error"`
	Message string             `json:"message"`
}

func (g *GigaChat) uploadFile(ctx context.Context, data []byte, mimeType, filename string) (string, error) {
	if mimeType == "" {
		mimeType = "image/png"
	}
	filename = multipartFilename(filename)

	var lastErr error
	for attempt := 1; attempt <= 2; attempt++ {
		token, err := g.accessToken(ctx)
		if err != nil {
			return "", err
		}

		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		headers := make(textproto.MIMEHeader)
		headers.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
		headers.Set("Content-Type", mimeType)
		part, err := writer.CreatePart(headers)
		if err != nil {
			return "", err
		}
		if _, err := part.Write(data); err != nil {
			return "", err
		}
		if err := writer.WriteField("purpose", "general"); err != nil {
			return "", err
		}
		if err := writer.Close(); err != nil {
			return "", err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/files", &body)
		if err != nil {
			return "", err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("Content-Type", writer.FormDataContentType())

		resp, err := g.client.Do(req)
		if err != nil {
			return "", fmt.Errorf("gigachat upload: %w", err)
		}
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()

		if resp.StatusCode == http.StatusUnauthorized && attempt == 1 {
			g.invalidateToken()
			lastErr = &gigaError{Status: resp.StatusCode, Body: strings.TrimSpace(string(respBody))}
			continue
		}

		var parsed gigaFile
		if err := json.Unmarshal(respBody, &parsed); err != nil {
			return "", fmt.Errorf("gigachat upload decode (HTTP %d): %w", resp.StatusCode, err)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := strings.TrimSpace(parsed.Message)
			if parsed.Error != nil && strings.TrimSpace(parsed.Error.Message) != "" {
				msg = parsed.Error.Message
			}
			if msg == "" {
				msg = strings.TrimSpace(string(respBody))
			}
			return "", &gigaError{Status: resp.StatusCode, Body: msg}
		}
		if parsed.ID == "" {
			return "", fmt.Errorf("gigachat upload: empty file id")
		}
		return parsed.ID, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("gigachat upload: request failed")
}

func (g *GigaChat) deleteFile(id string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	token, err := g.accessToken(ctx)
	if err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/files/"+url.PathEscape(id)+"/delete", nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := g.client.Do(req)
	if err != nil {
		return
	}
	_ = resp.Body.Close()
}

func multipartFilename(name string) string {
	name = strings.ReplaceAll(path.Base(strings.TrimSpace(name)), `"`, "")
	if name == "" || name == "." || name == "/" {
		return "document.png"
	}
	return name
}

func imageFilename(name string, index int, mimeType string) string {
	ext := ".png"
	switch strings.ToLower(mimeType) {
	case "image/jpeg", "image/jpg":
		ext = ".jpg"
	case "image/bmp":
		ext = ".bmp"
	case "image/tiff":
		ext = ".tiff"
	}
	base := strings.TrimSuffix(path.Base(strings.TrimSpace(name)), path.Ext(name))
	if base == "" || base == "." {
		base = "page"
	}
	if index > 0 {
		base = fmt.Sprintf("%s-%d", base, index)
	}
	return base + ext
}

func (g *GigaChat) Extract(ctx context.Context, c Content) (*ExtractionResult, error) {
	switch {
	case len(c.Images) > 0:
		return g.extractImages(ctx, c)
	case len(c.FileBytes) > 0:
		res, err := g.extractImage(ctx, c.FileBytes, c.MIME, imageFilename(c.Filename, 0, c.MIME))
		if err != nil {
			return nil, err
		}
		return res, nil
	case strings.TrimSpace(c.Text) != "":
		return g.extractText(ctx, c.Text)
	default:
		return nil, fmt.Errorf("gigachat: empty content")
	}
}

func (g *GigaChat) extractImages(ctx context.Context, c Content) (*ExtractionResult, error) {
	const concurrency = 3

	results := make([]*ExtractionResult, len(c.Images))
	errs := make([]error, len(c.Images))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, img := range c.Images {
		wg.Add(1)
		go func(i int, img ImagePart) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				errs[i] = ctx.Err()
				return
			}
			res, err := g.extractImage(ctx, img.Data, img.MIME, imageFilename(c.Filename, i+1, img.MIME))
			if err != nil {
				errs[i] = err
				return
			}
			results[i] = res
		}(i, img)
	}
	wg.Wait()

	merged := &ExtractionResult{}
	var failures []string
	for i := range c.Images {
		if errs[i] != nil {
			failures = append(failures, fmt.Sprintf("страница %d: %v", i+1, errs[i]))
			continue
		}
		if results[i] != nil {
			mergeExtraction(merged, results[i])
		}
	}
	if len(merged.Indicators) == 0 && len(merged.LabName) == 0 && len(failures) > 0 {
		return nil, fmt.Errorf("gigachat: %s", strings.Join(failures, "; "))
	}
	return merged, nil
}

func (g *GigaChat) extractImage(ctx context.Context, data []byte, mimeType, filename string) (*ExtractionResult, error) {
	fileID, err := g.uploadFile(ctx, data, mimeType, filename)
	if err != nil {
		return nil, err
	}
	defer g.deleteFile(fileID)

	messages := []gigaMessage{{
		Role:        "user",
		Content:     ExtractionSystemPrompt + "\n\nВерни результат строго как JSON-объект.",
		Attachments: []string{fileID},
	}}
	return g.extractJSON(ctx, messages)
}

func (g *GigaChat) extractText(ctx context.Context, text string) (*ExtractionResult, error) {
	messages := []gigaMessage{{
		Role:    "user",
		Content: ExtractionSystemPrompt + "\n\nТЕКСТ ДОКУМЕНТА:\n" + text + "\n\nВерни результат строго как JSON-объект.",
	}}
	return g.extractJSON(ctx, messages)
}

func (g *GigaChat) extractJSON(ctx context.Context, messages []gigaMessage) (*ExtractionResult, error) {
	out, err := g.chatCompletion(ctx, messages, extractionResponseFormat())
	if err != nil {
		var apiErr *gigaError
		if errors.As(err, &apiErr) && (apiErr.Status == http.StatusBadRequest || apiErr.Status == http.StatusUnprocessableEntity) {
			out, err = g.chatCompletion(ctx, messages, nil)
		}
		if err != nil {
			return nil, err
		}
	}
	return parseExtraction(out)
}

func extractionResponseFormat() *gigaResponseFormat {
	return &gigaResponseFormat{
		Type:   "json_schema",
		Strict: true,
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"lab_name":  map[string]any{"type": "string"},
				"test_date": map[string]any{"type": "string"},
				"indicators": map[string]any{
					"type": "array",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"code":            map[string]any{"type": "string"},
							"name":            map[string]any{"type": "string"},
							"value":           map[string]any{"type": "string"},
							"unit":            map[string]any{"type": "string"},
							"reference_range": map[string]any{"type": "string"},
							"test_date":       map[string]any{"type": "string"},
							"confidence":      map[string]any{"type": "number"},
						},
						"required":             []string{"code", "name", "value", "unit", "reference_range", "test_date", "confidence"},
						"additionalProperties": false,
					},
				},
			},
			"required":             []string{"lab_name", "test_date", "indicators"},
			"additionalProperties": false,
		},
	}
}

func mergeExtraction(dst, src *ExtractionResult) {
	if src == nil {
		return
	}
	if dst.LabName == "" {
		dst.LabName = src.LabName
	}
	if dst.TestDate == "" {
		dst.TestDate = src.TestDate
	}
	for _, ind := range src.Indicators {
		duplicate := false
		for _, existing := range dst.Indicators {
			if sameIndicator(existing, ind) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			dst.Indicators = append(dst.Indicators, ind)
		}
	}
}

func sameIndicator(a, b ExtractedIndicator) bool {
	return strings.EqualFold(strings.TrimSpace(a.Code), strings.TrimSpace(b.Code)) &&
		strings.EqualFold(strings.TrimSpace(a.Name), strings.TrimSpace(b.Name)) &&
		strings.TrimSpace(a.Value) == strings.TrimSpace(b.Value) &&
		strings.EqualFold(strings.TrimSpace(a.Unit), strings.TrimSpace(b.Unit)) &&
		strings.TrimSpace(a.TestDate) == strings.TrimSpace(b.TestDate)
}

func (g *GigaChat) Chat(ctx context.Context, system, question string, history []ChatMessage) (string, error) {
	messages := make([]gigaMessage, 0, len(history)+2)
	if strings.TrimSpace(system) != "" {
		messages = append(messages, gigaMessage{Role: "system", Content: system})
	}
	for _, m := range history {
		role := m.Role
		if role != "assistant" {
			role = "user"
		}
		messages = append(messages, gigaMessage{Role: role, Content: m.Content})
	}
	messages = append(messages, gigaMessage{Role: "user", Content: question})
	return g.chatCompletion(ctx, messages, nil)
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests ||
		code == http.StatusInternalServerError ||
		code == http.StatusBadGateway ||
		code == http.StatusServiceUnavailable ||
		code == http.StatusGatewayTimeout
}
