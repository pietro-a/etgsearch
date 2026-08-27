package cmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/pietro-a/etgsearch/internal/api"
	"github.com/pietro-a/etgsearch/internal/config"
	"github.com/pietro-a/etgsearch/internal/server"
	"github.com/pietro-a/etgsearch/oas"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Run REST server",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.GetConfig()
		if err := cfg.Validate(); err != nil {
			return err
		}

		logger := newJSONLogger()
		e := echo.New()
		e.Logger = logger
		e.Use(middleware.RequestLogger())
		e.Use(middleware.Recover())
		e.StaticFS("/swagger", echo.MustSubFS(oas.EmbedSwagger, "swagger"))
		e.FileFS("/api.yaml", "api.yaml", oas.EmbedSwagger)

		srv, err := server.New()
		if err != nil {
			return err
		}
		defer srv.Close()
		api.RegisterHandlers(e, srv)

		ctx, stop := signal.NotifyContext(
			context.Background(),
			os.Interrupt,
			syscall.SIGTERM,
		)
		defer stop()

		sc := echo.StartConfig{
			Address:         cfg.Server.AddrPort.String(),
			GracefulTimeout: 10 * time.Second,
		}

		return sc.Start(ctx, e)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().String("addr", config.DefaultAddrPort.String(), "server address and port")
}
