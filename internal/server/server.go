package server

import (
	"fmt"
	"time"

	"github.com/pietro-a/etgsearch/internal/cache"
	"github.com/pietro-a/etgsearch/pkg/config"
)

type Server struct {
	dataCache *cache.Cache
}

func New() (*Server, error) {
	cfg := config.GetConfig()
	d, err := time.ParseDuration(fmt.Sprintf("%vs", cfg.Server.MediaCacheTTL))
	if err != nil {
		return nil, err
	}
	return &Server{
		dataCache: cache.New(d),
	}, nil
}

func (s *Server) Close() {
	s.dataCache.Stop()
}
