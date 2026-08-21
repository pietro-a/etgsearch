package cache

import (
	"time"

	"github.com/google/uuid"
	"github.com/jellydator/ttlcache/v3"
	"github.com/pietro-a/etgsearch/internal/msg"
)

type Cache struct {
	MediaCache *ttlcache.Cache[uuid.UUID, msg.Media]
	PeerCache  *ttlcache.Cache[uuid.UUID, msg.Peer]
}

func New(ttl time.Duration) *Cache {
	c := &Cache{
		MediaCache: ttlcache.New(
			ttlcache.WithTTL[uuid.UUID, msg.Media](ttl),
		),
		PeerCache: ttlcache.New(
			ttlcache.WithTTL[uuid.UUID, msg.Peer](ttl),
		),
	}

	go c.MediaCache.Start()
	go c.PeerCache.Start()

	return c
}

func (c *Cache) Stop() {
	c.MediaCache.Stop()
	c.PeerCache.Stop()
}

func (c *Cache) AddMedia(m msg.Media) uuid.UUID {
	uuid := uuid.New()
	c.MediaCache.Set(uuid, m, ttlcache.DefaultTTL)

	return uuid
}

func (c *Cache) AddPeer(p msg.Peer) uuid.UUID {
	uuid := uuid.New()
	c.PeerCache.Set(uuid, p, ttlcache.DefaultTTL)

	return uuid
}
