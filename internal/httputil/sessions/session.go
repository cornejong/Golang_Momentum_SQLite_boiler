package sessions

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

// TODO: for all funcs using store.driver. First check if a driver is set before accessing it...

type PersistenceDriver[T Session] interface {
	Get(sessionID string) (T, error)
	GetAll() (map[string]T, error)
	Persist(session T) error
	Destroy(ses T) error
}

type Session interface {
	GetID() string
	GetExpiresAt() time.Time
	any
}

type NewSessionFunc[T Session] func(r *http.Request, lifetime time.Duration) T

// SessionStore holds the session data and settings
type SessionStore[T Session] struct {
	driver             PersistenceDriver[T]
	name               string
	lock               sync.RWMutex
	sessions           map[string]T
	newSession         NewSessionFunc[T]
	ctxKey             any
	expiration         time.Duration
	cleanupTicker      *time.Ticker
	cleanupQuitChannel chan struct{}
}

type OptionFunc[T Session] func(store *SessionStore[T])

func WithName[T Session](name string) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.name = name
	}
}

func WithNewSessionFunc[T Session](fun NewSessionFunc[T]) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.newSession = fun
	}
}

func WithLifetime[T Session](lifetime time.Duration) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.expiration = lifetime
	}
}

func WithContextKey[T Session](ctxKey any) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.ctxKey = ctxKey
	}
}

func (s *SessionStore[T]) GetLifetime() time.Duration {
	return s.expiration
}

func WithCleanup[T Session](interval time.Duration) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.cleanupTicker = time.NewTicker(interval)
		store.cleanupQuitChannel = make(chan struct{})

		go (func(ss *SessionStore[T]) {
			for {
				select {
				case <-store.cleanupTicker.C:
					slog.Info("[Sessions] Cleanup...")
					now := time.Now()
					for _, session := range store.sessions {
						if session.GetExpiresAt().Before(now) || session.GetExpiresAt() == now {
							if err := store.Destroy(session); err != nil {
								slog.Error(fmt.Sprintf("[Sessions] Error while destroying session with ID '%s': %s\n", session.GetID(), err))
								continue
							}

							slog.Info(fmt.Sprintf("[Sessions] Destroyed expired session with ID %s\n", session.GetID()))
						}
					}

				case <-store.cleanupQuitChannel:
					store.cleanupTicker.Stop()
					return
				}
			}
		})(store)
	}
}

func WithPersistedSessions[T Session](driver PersistenceDriver[T]) OptionFunc[T] {
	return func(store *SessionStore[T]) {
		store.driver = driver

		// var err error
		// store.sessions, err = store.driver.GetAll()
		// if err != nil {
		// 	slog.Error(fmt.Sprintf("[Sessions] Could not load persisted sessions: %s\n", err))
		// 	store.sessions = map[string]T{}
		// 	return
		// }
		//
		// slog.Info(fmt.Sprintf("[Sessions] Loaded %d valid persisted sessions\n", len(store.sessions)))
	}
}

// Init will initialize the SessionStore object
func (st *SessionStore[T]) Init(options ...OptionFunc[T]) {
	st.sessions = make(map[string]T)

	for _, option := range options {
		option(st)
	}

	if st.name == "" {
		st.name = "SESSION"
	}

	if st.expiration == 0*time.Second {
		st.expiration = time.Hour * 24 * 7
	}
}

// PutSession will store the session in the SessionStore.
// The session will automatically expire after defined SessionStore.sessionExpiration.
func (st *SessionStore[T]) PutSession(w http.ResponseWriter, r *http.Request, sess T) {
	st.lock.Lock()
	st.sessions[sess.GetID()] = sess
	st.lock.Unlock()

	cookie := &http.Cookie{
		Name:     st.name,
		Value:    sess.GetID(),
		Expires:  sess.GetExpiresAt(),
		HttpOnly: true,
		Secure:   r.URL.Scheme == "https",
		Path:     "/",
		Domain:   r.Host,
		SameSite: http.SameSiteStrictMode,
	}

	http.SetCookie(w, cookie)
}

// DeleteSession will delete the session from the SessionStore.
func (st *SessionStore[T]) DeleteSession(r *http.Request) {
	cookie, err := r.Cookie(st.name)
	if err != nil {
		slog.Error("[Sessions] Error while getting session cookie", "error", err)
		return
	}

	sessionID := cookie.Value

	st.lock.Lock()
	delete(st.sessions, sessionID)
	st.lock.Unlock()
}

// GetSessionFromRequest retrieves the session from the http.Request cookies.
// The function will return nil if the session does not exist within the http.Request cookies.
func (st *SessionStore[T]) GetSessionFromRequest(r *http.Request) (T, bool) {
	var empty T

	cookie, err := r.Cookie(st.name)
	if err != nil {
		slog.Error("[Sessions] Error while getting session cookie", "error", err)
		return empty, false
	}

	sessionID := cookie.Value

	sess, err := st.Get(sessionID)
	if err != nil {
		slog.Error("[Sessions] Error while getting session from storage", "error", err)
		return empty, false
	}

	return sess, true
}

// LoadSession will load the session into the http.Request context.
// A http.StatusUnauthorized will be retuned to the client if no session can be found.
func (st *SessionStore[T]) LoadSessionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			next.ServeHTTP(w, r)
			return
		}

		// TODO: Check if we can omit sessions for the login page
		// TODO: This so we can make the session lifetime an org setting
		sess, found := st.GetSessionFromRequest(r)
		if !found {
			sess = st.newSession(r, st.expiration)
			st.PutSession(w, r, sess)
			st.Persist(sess)
		}

		ctx := context.WithValue(r.Context(), st.ctxKey, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetSessionFromCtx retrieves the session from the http.Request context.
// The function will return nil if the session does not exist within the http.Request context.
func (st *SessionStore[T]) GetSessionFromCtx(r *http.Request) T {
	return r.Context().Value(st.ctxKey).(T)
}

func (st *SessionStore[T]) Get(sessionID string) (T, error) {
	defer st.lock.Unlock()
	st.lock.Lock()

	var sess T
	var err error
	var inMemory bool

	if sess, inMemory = st.sessions[sessionID]; inMemory {
		return sess, nil
	}

	if sess, err = st.driver.Get(sessionID); err != nil {
		return sess, err
	}

	st.sessions[sessionID] = sess

	return sess, nil
}

func (st *SessionStore[T]) GetAll() (map[string]T, error) {
	// TODO: update in memory map of sessions
	return st.driver.GetAll()
}

func (st *SessionStore[T]) Persist(ses T) error {
	defer st.lock.Unlock()
	st.lock.Lock()

	return st.driver.Persist(ses)
}

func (st *SessionStore[T]) Destroy(ses T) error {
	defer st.lock.Unlock()
	st.lock.Lock()

	err := st.driver.Destroy(ses)

	delete(st.sessions, ses.GetID())

	return err
}
