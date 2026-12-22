package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/dadyutenga/rigit/internal/app"
	"github.com/dadyutenga/rigit/internal/auth"
	"github.com/dadyutenga/rigit/internal/config"
	"github.com/dadyutenga/rigit/internal/database"
	"github.com/dadyutenga/rigit/internal/httpserver"
	"github.com/dadyutenga/rigit/internal/mail"
	"github.com/dadyutenga/rigit/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "err", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)}))
	slog.SetDefault(logger)

	ctx := context.Background()
	if err := database.Migrate(cfg.DatabaseURL, cfg.MigrationsPath); err != nil {
		slog.Error("migrate database", "err", err)
		os.Exit(1)
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	authService := auth.NewService(pool, cfg.SessionTTL)
	authService.ConfigureMail(mail.New(cfg.NjiwaMailURL, cfg.NjiwaMailAPIKey, cfg.NjiwaMailFrom), cfg.PublicURL)
	if err := authService.Bootstrap(ctx, cfg.BootstrapEmail, cfg.BootstrapPassword); err != nil {
		slog.Error("bootstrap owner", "err", err)
		os.Exit(1)
	}
	if token, err := authService.PrepareSetupToken(ctx, cfg.SetupToken); err != nil {
		slog.Error("prepare setup token", "err", err)
		os.Exit(1)
	} else if token != "" {
		if cfg.SetupToken != "" {
			slog.Info("setup token configured from SETUP_TOKEN")
		} else {
			slog.Info("setup token for first owner", "setup_token", token)
		}
	}
	if err := authService.DeleteExpiredSessions(ctx); err != nil {
		slog.Error("delete expired sessions", "err", err)
	}

	cookies := auth.CookieConfig{
		Secure: cfg.CookieSecure,
		Domain: cfg.CookieDomain,
		TTL:    cfg.SessionTTL,
	}
	auth.SetTrustedProxies(cfg.TrustedProxies)
	authHandler := auth.NewHandler(authService, cookies, auth.NewRateLimiter(8, 15*time.Minute))
	store, err := openStore(ctx, cfg)
	if err != nil {
		slog.Error("open object storage", "err", err)
		os.Exit(1)
	}
	if err := migrateLocalFiles(ctx, pool, cfg.StoragePath, store); err != nil {
		slog.Error("migrate local files", "err", err)
	}
	server := httpserver.New(pool, authHandler, authService, cfg.CORSOrigins, store, app.Options{
		QuotaBytes:      cfg.StorageQuotaBytes,
		ClamdAddr:       cfg.ClamdAddr,
		ClamAVEnabled:   cfg.ClamAVEnabled,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		Mail:            mail.New(cfg.NjiwaMailURL, cfg.NjiwaMailAPIKey, cfg.NjiwaMailFrom),
	}, cfg.APIRateLimit, cfg.APIRateWindow)

	workerCtx, stopWorker := context.WithCancel(context.Background())
	defer stopWorker()
	go app.NewScheduler(pool, mail.New(cfg.NjiwaMailURL, cfg.NjiwaMailAPIKey, cfg.NjiwaMailFrom)).Run(workerCtx)

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       120 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := authService.DeleteExpiredSessions(context.Background()); err != nil {
				slog.Error("delete expired sessions", "err", err)
			}
		}
	}()

	go func() {
		slog.Info("api listening", "addr", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	stopWorker()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
}

func openStore(ctx context.Context, cfg config.Config) (storage.Store, error) {
	if cfg.R2Bucket != "" {
		store, err := storage.NewR2(ctx, cfg.R2Endpoint, cfg.R2Bucket, cfg.R2AccessKeyID, cfg.R2SecretAccessKey, cfg.R2Region)
		if err != nil {
			return nil, err
		}
		slog.Info("object storage ready", "backend", "r2", "bucket", cfg.R2Bucket)
		return store, nil
	}
	store, err := storage.NewLocal(cfg.StoragePath)
	if err != nil {
		return nil, err
	}
	slog.Info("object storage ready", "backend", "local", "path", cfg.StoragePath)
	return store, nil
}

func migrateLocalFiles(ctx context.Context, pool *pgxpool.Pool, root string, store storage.Store) error {
	if _, ok := store.(*storage.R2); !ok {
		return nil
	}
	rows, err := pool.Query(ctx, `SELECT storage_key, mime_type FROM files`)
	if err != nil {
		return err
	}
	defer rows.Close()
	local, err := storage.NewLocal(root)
	if err != nil {
		return err
	}
	migrated := 0
	for rows.Next() {
		var key, mime string
		if err := rows.Scan(&key, &mime); err != nil {
			return err
		}
		for _, objectKey := range []string{key, key + ".thumb.jpg"} {
			exists, err := store.Exists(ctx, objectKey)
			if err != nil || exists {
				continue
			}
			present, err := local.Exists(ctx, objectKey)
			if err != nil || !present {
				continue
			}
			object, err := local.Open(ctx, objectKey)
			if err != nil {
				continue
			}
			data, err := storage.ReadAll(object)
			if err != nil {
				continue
			}
			contentType := mime
			if strings.HasSuffix(objectKey, ".thumb.jpg") {
				contentType = "image/jpeg"
			}
			if err := store.Put(ctx, objectKey, contentType, data); err == nil {
				migrated++
			}
		}
	}
	if migrated > 0 {
		slog.Info("migrated local files to r2", "objects", migrated)
	}
	return rows.Err()
}

func parseLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
