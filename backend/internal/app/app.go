package app

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gorilla/sessions"
	"golang.org/x/time/rate"

	"ai-med/backend/internal/ai"
	"ai-med/backend/internal/config"
	"ai-med/backend/internal/db"
	"ai-med/backend/internal/httpx"
	"ai-med/backend/internal/ratelimit"
	"ai-med/backend/internal/storage"
)

const sessionName = "aimed_session"

// App связывает конфигурацию, хранилище, БД и провайдер ИИ с HTTP-роутером
type App struct {
	cfg      *config.Config
	db       *db.DB
	store    storage.Storage
	ai       ai.Provider
	sessions *sessions.CookieStore
	limits   appLimits
}

type appLimits struct {
	login    *ratelimit.Limiter
	register *ratelimit.Limiter
	chat     *ratelimit.Limiter
	upload   *ratelimit.Limiter
	summary  *ratelimit.Limiter
	password *ratelimit.Limiter
	account  *ratelimit.Limiter
}

// New создаёт App
func New(cfg *config.Config, database *db.DB, store storage.Storage, provider ai.Provider) *App {
	cs := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	cs.Options = &sessions.Options{
		Path:     "/",
		HttpOnly: true,
		Secure:   cfg.RequireHTTPS,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   7 * 24 * 3600,
	}
	var limits appLimits
	if cfg.RateLimitEnabled {
		limits = appLimits{
			login:    ratelimit.New(rate.Every(6*time.Second), 10),
			register: ratelimit.New(rate.Every(12*time.Minute), 5),
			chat:     ratelimit.New(rate.Every(3*time.Second), 20),
			upload:   ratelimit.New(rate.Every(6*time.Minute), 10),
			summary:  ratelimit.New(rate.Every(6*time.Second), 10),
			password: ratelimit.New(rate.Every(6*time.Minute), 10),
			account:  ratelimit.New(rate.Every(10*time.Minute), 6),
		}
	}
	return &App{cfg: cfg, db: database, store: store, ai: provider, sessions: cs, limits: limits}
}

// Router собирает chi-роутер со всеми маршрутами и middleware
func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(a.httpsRedirect)
	r.Use(middleware.Recoverer)
	r.Use(a.cors)
	r.Use(a.loadSession)

	r.Get("/api/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]any{
			"status":   "ok",
			"provider": a.ai.Name(),
		})
	})

	r.Route("/api/auth", func(r chi.Router) {
		r.With(a.limit("register", a.limits.register)).Post("/register", a.register)
		r.With(a.limit("login", a.limits.login)).Post("/login", a.login)
		r.Post("/logout", a.logout)
		r.Get("/me", a.me)
	})

	r.Group(func(r chi.Router) {
		r.Use(a.requireAuth)

		r.Get("/api/consent", a.getConsent)
		r.Post("/api/consent", a.postConsent)

		r.With(a.limit("password", a.limits.password)).Post("/api/auth/password", a.changePassword)
		r.With(a.limit("account", a.limits.account)).Get("/api/account/export", a.exportAccount)
		r.With(a.limit("account", a.limits.account)).Delete("/api/account", a.deleteAccount)

		r.Group(func(r chi.Router) {
			r.Use(a.requireConsent)

			r.Get("/api/profile/questionnaire", a.getQuestionnaire)
			r.Put("/api/profile/questionnaire", a.putQuestionnaire)

			r.Get("/api/diagnoses", a.listDiagnoses)
			r.Post("/api/diagnoses", a.createDiagnosis)
			r.Put("/api/diagnoses/{id}", a.updateDiagnosis)
			r.Delete("/api/diagnoses/{id}", a.deleteDiagnosis)

			r.Get("/api/medications", a.listMedications)
			r.Post("/api/medications", a.createMedication)
			r.Put("/api/medications/{id}", a.updateMedication)
			r.Delete("/api/medications/{id}", a.deleteMedication)

			r.Get("/api/measurements", a.listMeasurements)
			r.Post("/api/measurements", a.createMeasurement)
			r.Put("/api/measurements/{id}", a.updateMeasurement)
			r.Delete("/api/measurements/{id}", a.deleteMeasurement)

			r.Get("/api/documents", a.listDocuments)
			r.With(a.limit("upload", a.limits.upload)).Post("/api/documents", a.createDocument)
			r.Get("/api/documents/{id}", a.getDocument)
			r.Delete("/api/documents/{id}", a.deleteDocument)
			r.Get("/api/documents/{id}/file", a.getDocumentFile)
			r.Get("/api/documents/{id}/status", a.getDocumentStatus)
			r.Get("/api/documents/{id}/indicators", a.listDocumentIndicators)
			r.Post("/api/documents/{id}/confirm-all", a.confirmAllIndicators)

			r.Put("/api/indicators/{id}", a.updateIndicator)
			r.Delete("/api/indicators/{id}", a.deleteIndicator)
			r.Post("/api/indicators/{id}/confirm", a.confirmIndicator)
			r.Post("/api/indicators/{id}/needs-review", a.needsReviewIndicator)
			r.Get("/api/indicators", a.listIndicators)
			r.Post("/api/indicators", a.createIndicator)
			r.Get("/api/indicators/catalog", a.listIndicatorCatalog)

			r.Get("/api/series", a.getSeries)

			r.Get("/api/recommendations", a.listRecommendations)
			r.Post("/api/recommendations", a.createRecommendation)
			r.Put("/api/recommendations/{id}", a.updateRecommendation)
			r.Delete("/api/recommendations/{id}", a.deleteRecommendation)

			r.Get("/api/summary", a.getSummary)
			r.Get("/api/doctor-summary", a.getDoctorSummary)
			r.With(a.limit("summary", a.limits.summary)).Post("/api/summary/overview", a.postOverview)
			r.With(a.limit("chat", a.limits.chat)).Post("/api/chat", a.postChat)
		})
	})

	return r
}

// --- посредники ---

// clientKey выбирает пользователя, если он уже аутентифицирован, иначе IP.
func clientKey(r *http.Request) string {
	if id := userIDFrom(r); id > 0 {
		return "u:" + strconv.Itoa(id)
	}
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	return "ip:" + ip
}

// limit применяет лимит к группе запросов; при превышении — 429 и Retry-After.
func (a *App) limit(scope string, l *ratelimit.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !a.cfg.RateLimitEnabled || l == nil {
				next.ServeHTTP(w, r)
				return
			}
			if !l.Allow(scope + ":" + clientKey(r)) {
				w.Header().Set("Retry-After", "60")
				httpx.Error(w, http.StatusTooManyRequests, "Слишком много запросов, попробуйте позже")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// requestIsHTTPS учитывает TLS и заголовок прокси.
func requestIsHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	proto := r.Header.Get("X-Forwarded-Proto")
	if i := strings.IndexByte(proto, ','); i >= 0 {
		proto = proto[:i]
	}
	return strings.EqualFold(strings.TrimSpace(proto), "https")
}

// httpsRedirect перенаправляет на https и включает HSTS, если REQUIRE_HTTPS=true.
// Health-check оставлен доступным по http для docker healthcheck.
func (a *App) httpsRedirect(next http.Handler) http.Handler {
	if !a.cfg.RequireHTTPS {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		if requestIsHTTPS(r) {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			next.ServeHTTP(w, r)
			return
		}
		host := r.Host
		if fwd := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fwd != "" {
			host = fwd
		}
		http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusPermanentRedirect)
	})
}

type ctxKey int

const (
	userIDKey ctxKey = iota
)

func userIDFrom(r *http.Request) int {
	if v, ok := r.Context().Value(userIDKey).(int); ok {
		return v
	}
	return 0
}

func (a *App) session(r *http.Request) *sessions.Session {
	s, _ := a.sessions.Get(r, sessionName)
	return s
}

func (a *App) loadSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := 0
		if s := a.session(r); s != nil {
			if v, ok := s.Values["user_id"].(int); ok {
				id = v
			}
		}
		ctx := context.WithValue(r.Context(), userIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *App) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := userIDFrom(r)
		if id == 0 {
			httpx.Error(w, http.StatusUnauthorized, "Требуется вход в систему")
			return
		}
		// Cookie подписана, но пользователь мог быть удалён: не пускаем
		// устаревшую сессию к данным.
		var exists bool
		if err := a.db.Pool.QueryRow(r.Context(),
			`SELECT EXISTS(SELECT 1 FROM users WHERE id=$1)`, id).Scan(&exists); err != nil {
			httpx.Error(w, http.StatusInternalServerError, "Не удалось проверить сессию")
			return
		}
		if !exists {
			a.clearSession(w, r)
			httpx.Error(w, http.StatusUnauthorized, "Требуется вход в систему")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) requireConsent(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := userIDFrom(r)
		var exists bool
		err := a.db.Pool.QueryRow(r.Context(),
			`SELECT EXISTS(SELECT 1 FROM consents WHERE user_id=$1)`, id).Scan(&exists)
		if err != nil {
			httpx.Error(w, http.StatusInternalServerError, "Не удалось проверить согласие")
			return
		}
		if !exists {
			httpx.Error(w, http.StatusForbidden, "Необходимо подтвердить согласие на обработку данных")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *App) cors(next http.Handler) http.Handler {
	allowed := make(map[string]bool, len(a.cfg.CORSOrigins))
	for _, o := range a.cfg.CORSOrigins {
		allowed[o] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// --- вспомогательные функции ---

// urlID парсит параметр URL chi в int
func urlID(r *http.Request, key string) (int, bool) {
	raw := strings.TrimSpace(chi.URLParam(r, key))
	if raw == "" {
		return 0, false
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// decode пишет 400 при ошибке разбора тела
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := httpx.Decode(w, r, v); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Некорректное тело запроса: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	httpx.JSON(w, http.StatusOK, v)
}
