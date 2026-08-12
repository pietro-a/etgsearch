package login

import (
	"context"
	"log/slog"

	"github.com/pietro-a/etgsearch/pkg/telegram"
)

func Login(sessionName string, logger *slog.Logger) {
	telegram := telegram.New(sessionName, context.Background(), logger)
	telegram.Run(func(ctx context.Context) error {
		return nil
	})
}
