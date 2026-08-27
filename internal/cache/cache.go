package cache

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jellydator/ttlcache/v3"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/internal/msg"
)

type SessionExpireFunc func(key string, session *auth.AuthSession)

type Cache struct {
	mediaCache   *ttlcache.Cache[uuid.UUID, msg.Media]
	peerCache    *ttlcache.Cache[uuid.UUID, msg.Peer]
	sessionCache *ttlcache.Cache[string, *auth.AuthSession]
}

func New(ttl, authTTL time.Duration) *Cache {
	c := &Cache{
		mediaCache: ttlcache.New(
			ttlcache.WithTTL[uuid.UUID, msg.Media](ttl),
		),
		peerCache: ttlcache.New(
			ttlcache.WithTTL[uuid.UUID, msg.Peer](ttl),
		),
		sessionCache: ttlcache.New(
			ttlcache.WithTTL[string, *auth.AuthSession](authTTL),
		),
	}

	go c.mediaCache.Start()
	go c.peerCache.Start()
	go c.sessionCache.Start()

	return c
}

func (c *Cache) Stop() {
	c.mediaCache.Stop()
	c.peerCache.Stop()
	c.sessionCache.Stop()
}

func (c *Cache) SetAuthExpirationCallback(onSessionExpire SessionExpireFunc) {
	c.sessionCache.OnEviction(func(ctx context.Context, er ttlcache.EvictionReason, item *ttlcache.Item[string, *auth.AuthSession]) {
		if er == ttlcache.EvictionReasonExpired {
			onSessionExpire(item.Key(), item.Value())
		}
	})
}

func (c *Cache) AddMedia(m msg.Media) uuid.UUID {
	uuid := uuid.New()
	c.mediaCache.Set(uuid, m, ttlcache.DefaultTTL)

	return uuid
}

func (c *Cache) GetMedia(id uuid.UUID) (msg.Media, bool) {
	item := c.mediaCache.Get(id)
	if item == nil {
		return msg.Media{}, false
	}

	return item.Value(), true
}

func (c *Cache) AddPeer(p msg.Peer) uuid.UUID {
	uuid := uuid.New()
	c.peerCache.Set(uuid, p, ttlcache.DefaultTTL)

	return uuid
}

func (c *Cache) GetPeer(id uuid.UUID) (msg.Peer, bool) {
	item := c.peerCache.Get(id)
	if item == nil {
		return msg.Peer{}, false
	}

	return item.Value(), true
}

func (c *Cache) AddSession(s *auth.AuthSession) string {
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(s.GetID().String())))
	c.sessionCache.Set(hash, s, ttlcache.DefaultTTL)

	return string(hash)
}

func (c *Cache) GetSession(hash string) (*auth.AuthSession, bool) {
	item := c.sessionCache.Get(hash)
	if item == nil {
		return nil, false
	}

	return item.Value(), true
}

func (c *Cache) DeleteSession(hash string) {
	c.sessionCache.Delete(hash)
}
