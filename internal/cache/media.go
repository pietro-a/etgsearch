package cache

import (
	"time"

	"github.com/google/uuid"
	"github.com/jellydator/ttlcache/v3"
	"github.com/pietro-a/etgsearch/internal/msg"
)

type MediaCache struct {
	Cache *ttlcache.Cache[uuid.UUID, msg.MediaAccess]
}

func NewMediaCache(ttl time.Duration) *MediaCache {
	c := &MediaCache{
		Cache: ttlcache.New(
			ttlcache.WithTTL[uuid.UUID, msg.MediaAccess](ttl),
		),
	}

	go c.Cache.Start()

	return c
}

func (c *MediaCache) Stop() {
	c.Cache.Stop()
}
