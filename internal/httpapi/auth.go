package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookieName = "budgeteate_session"
	sessionDuration   = 30 * 24 * time.Hour
	maxFailedLogins   = 5
	rateLimitWindow   = time.Minute
)

type loginRateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	nowFn    func() time.Time
}

func newLoginRateLimiter() *loginRateLimiter {
	return &loginRateLimiter{
		attempts: make(map[string][]time.Time),
		nowFn:    time.Now,
	}
}

func (l *loginRateLimiter) isBlocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.nowFn()
	valid := l.pruneLocked(ip, now)
	return len(valid) >= maxFailedLogins
}

func (l *loginRateLimiter) recordFailure(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.nowFn()
	valid := l.pruneLocked(ip, now)
	l.attempts[ip] = append(valid, now)
}

func (l *loginRateLimiter) reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, ip)
}

func (l *loginRateLimiter) pruneLocked(ip string, now time.Time) []time.Time {
	cutoff := now.Add(-rateLimitWindow)
	prev := l.attempts[ip]
	if len(prev) == 0 {
		return nil
	}
	valid := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	if len(valid) == 0 {
		delete(l.attempts, ip)
		return nil
	}
	l.attempts[ip] = valid
	return valid
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func verifyPINConstantTime(provided, expected string) bool {
	a := sha256.Sum256([]byte(provided))
	b := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

func (s *Server) signSessionToken(expiresAt time.Time) string {
	expStr := strconv.FormatInt(expiresAt.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(s.cfg.Auth.SessionSecret))
	_, _ = mac.Write([]byte(expStr))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("%s.%s", expStr, sig)
}

func (s *Server) verifySessionToken(token string, now time.Time) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	expUnix, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || now.Unix() > expUnix {
		return false
	}
	providedSig, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(s.cfg.Auth.SessionSecret))
	_, _ = mac.Write([]byte(parts[0]))
	expectedSig := mac.Sum(nil)
	return hmac.Equal(providedSig, expectedSig)
}

func (s *Server) isAuthenticated(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return false
	}
	return s.verifySessionToken(cookie.Value, s.nowFn())
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.isAuthenticated(r) {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next(w, r)
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if s.limiter.isBlocked(ip) {
		writeError(w, http.StatusTooManyRequests, "too many failed attempts; try again in a minute")
		return
	}

	var req struct {
		PIN string `json:"pin"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if !verifyPINConstantTime(req.PIN, s.cfg.Auth.WebPIN) {
		s.limiter.recordFailure(ip)
		writeError(w, http.StatusUnauthorized, "invalid PIN")
		return
	}

	s.limiter.reset(ip)
	expires := s.nowFn().Add(sessionDuration)
	token := s.signSessionToken(expires)

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(sessionDuration.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated":    true,
		"base_currency":    s.cfg.Finance.BaseCurrency,
		"ai_provider":      s.cfg.AI.Provider,
		"telegram_enabled": s.cfg.Telegram.Enabled,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (s *Server) handleAuthMe(w http.ResponseWriter, r *http.Request) {
	if !s.isAuthenticated(r) {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated":    true,
		"base_currency":    s.cfg.Finance.BaseCurrency,
		"ai_provider":      s.cfg.AI.Provider,
		"ai_model":         s.cfg.AI.Model,
		"telegram_enabled": s.cfg.Telegram.Enabled,
	})
}
