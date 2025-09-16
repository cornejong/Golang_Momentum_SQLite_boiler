package session

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"time"

	"corne.dev/boilerplates/go_momentum/domains/user"
	"corne.dev/boilerplates/go_momentum/internal/httputil/sessions"
)

var Sessions sessions.SessionStore[*Session]

type Session struct {
	// Infrastructure session keys
	// DO NOT CHANGE, REQUIRED FOR SESSION OPERATIONS
	ID        string
	ExpiresAt time.Time

	// App specific session keys
	HasUser bool
	User    *user.User
}

func (s *Session) GetID() string {
	return s.ID
}

func (s *Session) GetExpiresAt() time.Time {
	return s.ExpiresAt
}

func (s *Session) GetShareableSession() map[string]any {
	return map[string]any{
		"ID":        s.ID,
		"ExpiresAt": s.ExpiresAt,
		"HasUser":   s.HasUser,
	}
}

func NewSession(r *http.Request, lifetime time.Duration) *Session {
	return &Session{
		ID:        randBase64String(33),
		ExpiresAt: time.Now().Add(lifetime),
	}
}

func randBase64String(entropyBytes int) string {
	b := make([]byte, entropyBytes)
	rand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}
