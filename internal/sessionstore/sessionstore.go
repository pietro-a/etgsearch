package sessionstore

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

type SessionStore struct {
	sessionPath string
}

func New(sessionPath string) *SessionStore {
	return &SessionStore{
		sessionPath: sessionPath,
	}
}

func (s *SessionStore) Delete(sessionID uuid.UUID) error {
	sessionFile := filepath.Join(
		s.sessionPath,
		fmt.Sprintf("%s.json", sessionID.String()),
	)

	stat, err := os.Stat(sessionFile)
	if err != nil {
		switch {
		case os.IsNotExist(err):
			return nil
		default:
			return err
		}
	}
	if !stat.Mode().IsRegular() {
		return etgerr.ErrInvalidSessionFile
	}

	return os.Remove(sessionFile)
}
