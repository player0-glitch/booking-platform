package middleware

import (
	"fmt"
	"net/http"

	gorillaSessions "github.com/gorilla/sessions"
)

const (
	SessionType = "session_type"
)

type SessionManager interface {
	Get(r *http.Request) (*gorillaSessions.Session, error)
	Save(w http.ResponseWriter,
		r *http.Request,
		session *gorillaSessions.Session,
	) error
}
type Session struct {
	manager SessionManager
}

func NewSession(manager SessionManager) *Session {
	return &Session{
		manager: manager,
	}
}

func (s *Session) EnsureAnonymous(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, err := s.manager.Get(r)
		if err != nil {
			http.Error(w, "unable to load session", http.StatusInternalServerError)
			return
		}
		fmt.Printf("This is what is in the session right now: %+v\n", sess)
		// Authenticated User (already exists that's how they logged in to be 'authenticated')
		if sess.Values[SessionType] != "anonymous" {
			sess.Values[SessionType] = "anonymous"

			if err := s.manager.Save(w, r, sess); err != nil {
				http.Error(w, "unable to save token", http.StatusInternalServerError)
				return
			}
		} else if sess.IsNew {
			if err := s.manager.Save(w, r, sess); err != nil {
				http.Error(w, "unable to save anonymous session", http.StatusInternalServerError)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
