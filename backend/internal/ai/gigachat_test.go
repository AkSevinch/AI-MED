package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type gigaTestServer struct {
	*httptest.Server
	mu          sync.Mutex
	authCalls   int
	uploadCalls int
	chatCalls   int
	deleteCalls int
	tokens      []string
}

func newGigaTestServer(t *testing.T, chatHandler func(http.ResponseWriter, *http.Request)) *gigaTestServer {
	t.Helper()
	ts := &gigaTestServer{tokens: []string{"token-1", "token-2"}}
	mux := http.NewServeMux()
	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		ts.mu.Lock()
		i := ts.authCalls
		ts.authCalls++
		ts.mu.Unlock()
		if r.Method != http.MethodPost {
			t.Errorf("auth method = %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Basic ") {
			t.Errorf("auth header = %q", got)
		}
		if r.Header.Get("RqUID") == "" {
			t.Error("missing RqUID")
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("parse auth form: %v", err)
		}
		token := ts.tokens[len(ts.tokens)-1]
		if i < len(ts.tokens) {
			token = ts.tokens[i]
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": token,
			"expires_at":   time.Now().Add(time.Hour).UnixMilli(),
		})
	})
	mux.HandleFunc("/v1/files", func(w http.ResponseWriter, r *http.Request) {
		ts.mu.Lock()
		ts.uploadCalls++
		ts.mu.Unlock()
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
		}
		if got := r.FormValue("purpose"); got != "general" {
			t.Errorf("purpose = %q", got)
		}
		file, _, err := r.FormFile("file")
		if err != nil {
			t.Errorf("form file: %v", err)
			return
		}
		_ = file.Close()
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "file-1"})
	})
	mux.HandleFunc("/v1/files/", func(w http.ResponseWriter, r *http.Request) {
		ts.mu.Lock()
		ts.deleteCalls++
		ts.mu.Unlock()
		if !strings.HasSuffix(r.URL.Path, "/delete") {
			t.Errorf("delete path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		ts.mu.Lock()
		ts.chatCalls++
		ts.mu.Unlock()
		var req struct {
			Model          string              `json:"model"`
			Messages       []gigaMessage       `json:"messages"`
			ResponseFormat *gigaResponseFormat `json:"response_format"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode chat: %v", err)
		}
		if req.Model != "GigaChat-2-Max" {
			t.Errorf("model = %q", req.Model)
		}
		if len(req.Messages) == 0 {
			t.Error("empty messages")
		}
		if chatHandler != nil {
			chatHandler(w, r)
			return
		}
		writeGigaChatJSON(w, `{"lab_name":"Лаборатория","test_date":"2026-01-02","indicators":[{"code":"glucose","name":"Глюкоза","value":"5.1","unit":"ммоль/л","reference_range":"3.9-5.6","test_date":"2026-01-02","confidence":0.95}]}`)
	})
	ts.Server = httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts
}

func writeGigaChatJSON(w http.ResponseWriter, content string) {
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []map[string]any{{
			"message": map[string]any{"content": content},
		}},
	})
}

func (ts *gigaTestServer) provider() *GigaChat {
	return NewGigaChat("auth-key", "GIGACHAT_API_PERS", "GigaChat-2-Max", ts.URL+"/v1", ts.URL+"/auth", 5*time.Second)
}

func TestGigaChatExtractImagesCachesTokenAndMerges(t *testing.T) {
	ts := newGigaTestServer(t, nil)
	p := ts.provider()
	res, err := p.Extract(context.Background(), Content{
		Filename: "report.pdf",
		Images: []ImagePart{
			{Data: []byte("page-1"), MIME: "image/png"},
			{Data: []byte("page-2"), MIME: "image/png"},
		},
	})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(res.Indicators) != 1 {
		t.Fatalf("indicators = %d, want 1", len(res.Indicators))
	}
	if res.LabName != "Лаборатория" {
		t.Errorf("lab = %q", res.LabName)
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.authCalls != 1 {
		t.Errorf("auth calls = %d, want 1", ts.authCalls)
	}
	if ts.uploadCalls != 2 {
		t.Errorf("upload calls = %d, want 2", ts.uploadCalls)
	}
	if ts.chatCalls != 2 {
		t.Errorf("chat calls = %d, want 2", ts.chatCalls)
	}
	if ts.deleteCalls != 2 {
		t.Errorf("delete calls = %d, want 2", ts.deleteCalls)
	}
}

func TestGigaChatRetriesUnauthorized(t *testing.T) {
	ts := newGigaTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer token-1" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "expired"})
			return
		}
		writeGigaChatJSON(w, `{"lab_name":"","test_date":"","indicators":[]}`)
	})
	p := ts.provider()
	if _, err := p.Extract(context.Background(), Content{Text: "глюкоза 5.1"}); err != nil {
		t.Fatalf("extract: %v", err)
	}
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.authCalls != 2 {
		t.Errorf("auth calls = %d, want 2", ts.authCalls)
	}
}

func TestGigaChatFallsBackFromJSONSchema(t *testing.T) {
	var schemaCalls int
	mux := http.NewServeMux()
	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "token-1",
			"expires_at":   time.Now().Add(time.Hour).UnixMilli(),
		})
	})
	mux.HandleFunc("/v1/files", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "file-1"})
	})
	mux.HandleFunc("/v1/files/", func(w http.ResponseWriter, r *http.Request) {})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ResponseFormat *gigaResponseFormat `json:"response_format"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.ResponseFormat != nil {
			schemaCalls++
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"message": "response_format unsupported"})
			return
		}
		writeGigaChatJSON(w, `{"lab_name":"","test_date":"","indicators":[{"code":"glucose","name":"Глюкоза","value":"5.1","unit":"ммоль/л","reference_range":"","test_date":"","confidence":0.9}]}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	p := NewGigaChat("auth-key", "GIGACHAT_API_PERS", "GigaChat-2-Max", server.URL+"/v1", server.URL+"/auth", 5*time.Second)
	res, err := p.Extract(context.Background(), Content{FileBytes: []byte("image"), MIME: "image/png", Filename: "scan.png"})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(res.Indicators) != 1 {
		t.Fatalf("indicators = %d, want 1", len(res.Indicators))
	}
	if schemaCalls != 1 {
		t.Errorf("schema calls = %d, want 1", schemaCalls)
	}
}

func TestGigaChatUploadIsMultipart(t *testing.T) {
	var boundary string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/auth":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "t", "expires_at": time.Now().Add(time.Hour).UnixMilli()})
		case "/v1/files":
			boundary = r.Header.Get("Content-Type")
			if err := r.ParseMultipartForm(10 << 20); err != nil {
				t.Errorf("multipart: %v", err)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "f"})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()
	p := NewGigaChat("k", "", "", server.URL+"/v1", server.URL+"/auth", 5*time.Second)
	if _, err := p.uploadFile(context.Background(), []byte("data"), "image/jpeg", "x.jpg"); err != nil {
		t.Fatalf("upload: %v", err)
	}
	if !strings.HasPrefix(boundary, "multipart/form-data; boundary=") {
		t.Fatalf("content-type = %q", boundary)
	}
}

func TestNewProviderSelection(t *testing.T) {
	if p := New(Options{Provider: "mock", AllowMock: true}); p.Name() != "mock" {
		t.Errorf("mock name = %q", p.Name())
	}
	if p := New(Options{Provider: "gigachat"}); p.Name() != "unavailable" {
		t.Errorf("missing key name = %q", p.Name())
	}
	p := New(Options{
		Provider:        "gigachat",
		GigaChatKey:     "key",
		GigaChatScope:   "GIGACHAT_API_PERS",
		GigaChatModel:   "GigaChat-2-Max",
		GigaChatBaseURL: "https://api.giga.chat/v1",
		GigaChatAuthURL: "https://ngw.devices.sberbank.ru:9443/api/v2/oauth",
		GigaChatTimeout: time.Second,
	})
	if p.Name() != "gigachat" {
		t.Errorf("gigachat name = %q", p.Name())
	}
}
