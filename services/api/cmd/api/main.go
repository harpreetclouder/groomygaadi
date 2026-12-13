// Command api runs the GroomyGaadi HTTP API (`api serve`) or applies database migrations (`api migrate`).
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/groomygaadi/api/internal/addresses"
	"github.com/groomygaadi/api/internal/bookings"
	"github.com/groomygaadi/api/internal/catalog"
	"github.com/groomygaadi/api/internal/customers"
	"github.com/groomygaadi/api/internal/dispatch"
	"github.com/groomygaadi/api/internal/httpapi"
	"github.com/groomygaadi/api/internal/identity"
	"github.com/groomygaadi/api/internal/launch"
	"github.com/groomygaadi/api/internal/mechanics"
	"github.com/groomygaadi/api/internal/notifications"
	"github.com/groomygaadi/api/internal/platform/config"
	"github.com/groomygaadi/api/internal/platform/db"
	"github.com/groomygaadi/api/internal/platform/idempotency"
	"github.com/groomygaadi/api/internal/providers/email"
	"github.com/groomygaadi/api/internal/providers/sandbox"
	"github.com/groomygaadi/api/internal/reviews"
	"github.com/groomygaadi/api/internal/serviceability"
	"github.com/groomygaadi/api/internal/slots"
	"github.com/groomygaadi/api/internal/tracking"
	"github.com/groomygaadi/api/internal/vehicles"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	switch cmd {
	case "migrate":
		if err := db.Migrate(ctx, cfg.DatabaseURL); err != nil {
			return err
		}
		logger.Info("migrations complete")
		return nil
	case "serve":
		return serve(ctx, cfg, logger)
	default:
		return fmt.Errorf("unknown command %q (use serve or migrate)", cmd)
	}
}

func serve(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	otp, err := sandbox.NewOTPSender(cfg.Env, pool)
	if err != nil {
		return err
	}
	identitySvc := identity.NewService(pool, cfg.OTPPepper, otp)
	if cfg.OTPProvider == "static" {
		identitySvc.UseStaticOTP(cfg.OTPStaticCode)
	}
	mailer, err := email.NewFromConfig(cfg, pool)
	if err != nil {
		return err
	}
	notify := notifications.NewService(pool)
	notify.UseMailer(mailer)
	notify.UseFormInbox(cfg.FormNotifyEmail)

	identitySvc.UseOAuth(identity.OAuthConfig{
		Env:                cfg.Env,
		WebOrigin:          cfg.WebOrigin,
		GoogleClientID:     cfg.GoogleClientID,
		GoogleClientSecret: cfg.GoogleClientSecret,
		AppleClientID:      cfg.AppleClientID,
		AppleTeamID:        cfg.AppleTeamID,
		AppleKeyID:         cfg.AppleKeyID,
		ApplePrivateKey:    cfg.ApplePrivateKey,
	})

	handler := httpapi.NewRouter(httpapi.Deps{
		Pool:           pool,
		Identity:       identitySvc,
		Customers:      customers.NewService(pool),
		Vehicles:       vehicles.NewService(pool),
		Addresses:      addresses.NewService(pool),
		Catalog:        catalog.NewService(pool),
		Serviceability: serviceability.NewService(pool),
		Slots:          slots.NewService(pool),
		Bookings:       bookings.NewService(pool, slots.NewService(pool)),
		Dispatch:       dispatch.NewService(pool),
		Mechanics:      mechanics.NewService(pool),
		Notifications:  notify,
		Launch:         launch.NewService(pool, notify),
		Reviews:        reviews.NewService(pool),
		Tracking:       tracking.NewService(pool),
		Idempotency:    idempotency.NewStore(pool),
		CookieSecure:   cfg.CookieSecure,
	}, cfg.AppOrigins, logger)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", cfg.HTTPAddr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	logger.Info("shutting down")
	return srv.Shutdown(shutdownCtx)
}
