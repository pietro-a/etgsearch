package config

import (
	"os"
	"path/filepath"

	"github.com/go-faster/errors"
	"github.com/pietro-a/etgsearch/pkg/config"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

const (
	SessionDirName = "session"
)

func SessionPath() (string, error) {
	cfgPath, err := config.ConfigPath()
	if err != nil {
		return "", errors.Wrap(err, etgerr.ErrConfig.Error())
	}

	sessionPath := filepath.Join(cfgPath, SessionDirName)
	if err := os.MkdirAll(sessionPath, 0755); err != nil {
		return "", errors.Wrap(err, etgerr.ErrConfig.Error())
	}

	return sessionPath, nil
}
