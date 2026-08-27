package sessiondb

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	bolt "go.etcd.io/bbolt"
	berr "go.etcd.io/bbolt/errors"
)

const (
	sessionDBBucket      = "etgsearch"
	sessionDBOpenTimeout = 2 * time.Second
)

type SessionDB struct {
	db *bolt.DB
}

func New(sessionDBPath string) (*SessionDB, error) {
	db, err := bolt.Open(sessionDBPath, 0600, &bolt.Options{
		Timeout: sessionDBOpenTimeout,
	})
	if err != nil {
		return nil, err
	}

	if err = db.Update(func(tx *bolt.Tx) error {
		if _, err := tx.CreateBucket([]byte(sessionDBBucket)); err != nil && !errors.Is(err, berr.ErrBucketExists) {
			db.Close()
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &SessionDB{
		db: db,
	}, err
}

func (s *SessionDB) Close() error {
	return s.db.Close()
}

func (s *SessionDB) StoreSession(sessionHash string, sessionID uuid.UUID) error {
	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(sessionDBBucket))
		if b == nil {
			return etgerr.ErrDBBucketNotFound
		}
		return b.Put([]byte(sessionHash), sessionID[:])
	})

	return err
}

func (s *SessionDB) GetSession(sessionHash string) (uuid.UUID, bool) {
	var (
		sessionID uuid.UUID
		ok        bool
	)
	s.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(sessionDBBucket))
		if v := b.Get([]byte(sessionHash)); v != nil {
			res, err := uuid.FromBytes(v)
			if err == nil {
				sessionID = res
				ok = true
			}
		}
		return nil
	})

	return sessionID, ok
}

func (s *SessionDB) DeleteSession(sessionHash string) error {
	err := s.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(sessionDBBucket))
		if b == nil {
			return etgerr.ErrDBBucketNotFound
		}
		return b.Delete([]byte(sessionHash))
	})

	return err
}
