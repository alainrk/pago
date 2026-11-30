package web

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"pago/internal/ai"
	"pago/internal/client"
	"pago/internal/model"
	"pago/internal/repository"

	"github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

type Repositories struct {
	Users        repository.Users
	Transactions repository.Transactions
	Auth         repository.Auth
	WebAuthn     *repository.WebAuthn
	Budgets      repository.Budgets
	Recurring    repository.Recurring
}

type Server struct {
	logger         *logrus.Logger
	repositories   Repositories
	llm            ai.LLM
	loginLimiter   map[string]*limiterEntry
	loginLimiterMu sync.Mutex
	limitersPruned time.Time
	google         googleConfig
}

func NewServer(logger *logrus.Logger, repos Repositories, llm ai.LLM) *Server {
	google, err := loadGoogleConfig()
	if err != nil {
		logger.Errorf("Google sign-in is off: %v", err)
	}
	for _, c := range google.clients {
		logger.Infof("Google sign-in enabled on host %s", c.host)
	}

	return &Server{
		logger:         logger,
		repositories:   repos,
		llm:            llm,
		loginLimiter:   make(map[string]*limiterEntry),
		loginLimiterMu: sync.Mutex{},
		google:         google,
	}
}

func (s *Server) Router() http.Handler {
	return Router(s)
}

// limiterIdle is how long a limiter can go unused before it is dropped. All
// our limiters refill completely well within this time, so dropping one is
// the same as keeping a full one.
const limiterIdle = 10 * time.Minute

type limiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func (s *Server) getLimiter(key string) *rate.Limiter {
	return s.getLimiterWithRate(key, time.Minute, 5) // 5 requests per minute
}

// getLimiterWithRate is like getLimiter but with a caller-chosen rate. Keys
// should be prefixed (for example "parse:<user>") so they never collide with
// the login limiter, which is keyed by client IP.
func (s *Server) getLimiterWithRate(key string, every time.Duration, burst int) *rate.Limiter {
	s.loginLimiterMu.Lock()
	defer s.loginLimiterMu.Unlock()

	now := time.Now()
	if now.Sub(s.limitersPruned) > time.Minute {
		for k, e := range s.loginLimiter {
			if now.Sub(e.lastSeen) > limiterIdle {
				delete(s.loginLimiter, k)
			}
		}
		s.limitersPruned = now
	}

	e, exists := s.loginLimiter[key]
	if !exists {
		e = &limiterEntry{limiter: rate.NewLimiter(rate.Every(every), burst)}
		s.loginLimiter[key] = e
	}
	e.lastSeen = now

	return e.limiter
}

// clientIP returns the IP of the person making the request. The server only
// runs behind Caddy, on a private Docker network, and Caddy sets X-Real-IP to
// the real visitor. The header is trusted only when the request comes from a
// private address, so a direct caller cannot pick its own IP.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer := net.ParseIP(host)
	if peer != nil && (peer.IsPrivate() || peer.IsLoopback()) {
		if real := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); real != nil {
			return real.String()
		}
	}
	return host
}

// Middleware to log requests. The host and the bearer flag show which
// hostname API clients still call, which matters during a domain move.
func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, bearer := extractBearerToken(r)
		s.logger.Infof("%s %s %s %s bearer=%v", clientIP(r), r.Host, r.Method, r.URL.Path, bearer)
		next.ServeHTTP(w, r)
	})
}

// securityHeadersMiddleware adds security headers to all responses
func (s *Server) securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent clickjacking
		w.Header().Set("X-Frame-Options", "DENY")

		// Prevent XSS and restrict resource loading
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'")

		// Prevent MIME type sniffing
		w.Header().Set("X-Content-Type-Options", "nosniff")

		// Control referrer information
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Disable unnecessary browser features
		w.Header().Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		// Legacy XSS protection (for older browsers)
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimit(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limiter := s.getLimiter("ip:" + clientIP(r))
		if !limiter.Allow() {
			s.sendJSONError(w, "Too many requests", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	}
}

// API key limits. Every key of one account shares one bucket, so making more
// keys does not raise the limit: 400 requests at once, refilled at one every
// 150 ms (400 per minute).
const (
	apiKeyEvery = 150 * time.Millisecond
	apiKeyBurst = 400
)

// Wrong keys are limited per visitor, so nobody can guess keys or make the
// server look up junk in the database all day: 10 wrong tries, refilled at
// one every 6 seconds.
const (
	badKeyEvery = 6 * time.Second
	badKeyBurst = 10
)

// allowAPIKey takes one request from the account's API key budget.
func (s *Server) allowAPIKey(tgID int64) bool {
	return s.getLimiterWithRate("apikey:"+strconv.FormatInt(tgID, 10), apiKeyEvery, apiKeyBurst).Allow()
}

// tooManyBadKeys tells whether this visitor has used up their wrong tries.
// It does not take a try: only noteBadKey does.
func (s *Server) tooManyBadKeys(ip string) bool {
	return s.getLimiterWithRate("badkey:"+ip, badKeyEvery, badKeyBurst).Tokens() < 1
}

// noteBadKey records one wrong key from this visitor.
func (s *Server) noteBadKey(ip string) {
	s.getLimiterWithRate("badkey:"+ip, badKeyEvery, badKeyBurst).Allow()
}

// sendRateLimited answers 429 and tells the client when to try again.
func (s *Server) sendRateLimited(w http.ResponseWriter, wait time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(max(1, int(wait.Seconds()))))
	s.sendJSONError(w, "Too many requests", http.StatusTooManyRequests)
}

// sessionOnly refuses API keys. It is for account management (API keys,
// passkeys): a leaked key must not be able to make new keys or change how
// the account signs in. Use it inside requireAuth.
func (s *Server) sessionOnly(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, bearer := extractBearerToken(r); bearer {
			s.sendJSONError(w, "This can only be done in the web app, not with an API key", http.StatusForbidden)
			return
		}
		handler(w, r)
	}
}

// Middleware to require authentication.
//
// Accepts either:
//   - Authorization: Bearer <key>: an API key made in Settings (api_tokens table)
//   - session_id cookie: interactive web session
//
// API keys are rate limited, see allowAPIKey and tooManyBadKeys.
//
// API-style requests (path under /web/api/, Accept: application/json, or a bearer
// header was provided) receive a 401 JSON error on failure; browser requests are
// redirected to /web/login.
func (s *Server) requireAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bearer, hasBearer := extractBearerToken(r)
		if hasBearer {
			ip := clientIP(r)
			if s.tooManyBadKeys(ip) {
				s.sendRateLimited(w, badKeyEvery)
				return
			}
			user, tok, err := s.repositories.Auth.LookupAPIToken(bearer)
			if err != nil {
				s.noteBadKey(ip)
				s.sendJSONError(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}
			if !s.allowAPIKey(user.TgID) {
				s.sendRateLimited(w, apiKeyEvery)
				return
			}
			go func(id int64) {
				if err := s.repositories.Auth.TouchAPIToken(id); err != nil {
					s.logger.Warnf("failed to touch api token %d: %v", id, err)
				}
			}(tok.ID)
			ctx := client.SetUserInContext(r.Context(), user)
			handler(w, r.WithContext(ctx))
			return
		}

		session, err := s.getSession(r)
		if err != nil || session == nil || !session.IsValid() {
			if isAPIRequest(r) {
				s.sendJSONError(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, basePath+"/login", http.StatusSeeOther)
			return
		}

		ctx := client.SetUserInContext(r.Context(), session.User)
		handler(w, r.WithContext(ctx))
	}
}

// extractBearerToken pulls the token from an `Authorization: Bearer <token>` header.
// Returns (token, true) only when the scheme matches; an Authorization header with
// a different scheme returns ("", false) so it can fall through to cookie auth.
func extractBearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	const prefix = "Bearer "
	if len(h) < len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(h[len(prefix):]), true
}

// isAPIRequest returns true if the caller looks like a programmatic client
// (path under /web/api/ or an explicit JSON Accept header).
func isAPIRequest(r *http.Request) bool {
	if strings.HasPrefix(r.URL.Path, basePath+"/api/") {
		return true
	}
	return strings.Contains(r.Header.Get("Accept"), "application/json")
}

// Helper to get session from cookie
func (s *Server) getSession(r *http.Request) (*model.WebSession, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil, err
	}

	session, err := s.repositories.Auth.GetWebSession(cookie.Value)
	if err != nil {
		return nil, err
	}

	// Load user data
	user, err := s.repositories.Users.GetByTgID(session.TgID)
	if err != nil {
		return nil, err
	}
	session.User = &user

	return session, nil
}
