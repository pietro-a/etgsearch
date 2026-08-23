package server

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/internal/cache"
	"github.com/pietro-a/etgsearch/pkg/config"
)

const (
	sessCookieName = "etg_session"
)

type Server struct {
	dataCache *cache.Cache
	authMu    sync.Mutex
	sessions  map[uuid.UUID]*auth.AuthSession
}

func New() (*Server, error) {
	cfg := config.GetConfig()
	d, err := time.ParseDuration(fmt.Sprintf("%vs", cfg.Server.MediaCacheTTL))
	if err != nil {
		return nil, err
	}
	return &Server{
		dataCache: cache.New(d),
		sessions:  make(map[uuid.UUID]*auth.AuthSession),
	}, nil
}

func (s *Server) Close() {
	s.dataCache.Stop()
}
