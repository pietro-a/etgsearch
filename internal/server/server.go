package server

import (
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/internal/cache"
	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/internal/sessiondb"
	"github.com/pietro-a/etgsearch/internal/sessionstore"
)

const (
	sessCookieName = "etg_session"
)

type Server struct {
	dataCache    *cache.Cache
	sessionDB    *sessiondb.SessionDB
	sessionStore *sessionstore.SessionStore
}

func New() (*Server, error) {
	cfg := config.GetConfig()

	sessionDBPath, err := config.SessionDBPath()
	if err != nil {
		return nil, err
	}
	sessionDB, err := sessiondb.New(sessionDBPath)
	if err != nil {
		return nil, err
	}

	sessionPath, err := config.SessionPath()
	if err != nil {
		return nil, err
	}

	s := &Server{
		dataCache: cache.New(
			cfg.Server.MediaCacheTTL.Duration(),
			cfg.Server.AuthTimeout.Duration(),
		),
		sessionDB:    sessionDB,
		sessionStore: sessionstore.New(sessionPath),
	}
	s.dataCache.SetAuthExpirationCallback(s.expireAuthSession)

	return s, nil
}

func (s *Server) Close() {
	s.dataCache.Stop()
	s.sessionDB.Close()
}

func (s *Server) expireAuthSession(sessionHash string, session *auth.AuthSession) {
	if session.GetState() == auth.AuthAuthorized {
		return
	}
	// logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{}))
	// logger.Info("Expire called")
	session.Cancel()
	s.sessionStore.Delete(session.GetID())
}
