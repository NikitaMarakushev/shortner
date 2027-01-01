package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"shortener/internal/analytics"
	"shortener/internal/auth"
	"shortener/internal/link"
	"shortener/internal/storage/postgres"
	"shortener/internal/storage/redisstore"
	httpapi "shortener/internal/transport/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	opts, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		return err
	}
	opts.DialTimeout = 200 * time.Millisecond
	opts.ReadTimeout = 100 * time.Millisecond
	opts.WriteTimeout = 100 * time.Millisecond
	rdb := redis.NewClient(opts)
	defer rdb.Close()

	secret, salt := os.Getenv("JWT_SECRET"), os.Getenv("IP_SALT")
	if len(secret) < 32 || salt == "" {
		return errors.New("JWT_SECRET (32+ bytes) and IP_SALT are required")
	}

	repo := postgres.NewLinks(pool)
	links := link.NewService(redisstore.NewCachedLinks(repo, rdb))
	authSvc := auth.NewService(postgres.NewUsers(pool), []byte(secret))
	limiter := redisstore.NewLimiter(rdb, 20, time.Minute)

	producer := analytics.NewProducer(os.Getenv("KAFKA_BROKER"))
	defer producer.Close()
	ch := analytics.NewClickHouse(os.Getenv("CLICKHOUSE_URL"),
		os.Getenv("CLICKHOUSE_USER"), os.Getenv("CLICKHOUSE_PASSWORD"))

	srv := &http.Server{
		Addr: ":8080",
		Handler: httpapi.NewRouter(links, authSvc, limiter, httpapi.Analytics{
			Tracker: producer, Stats: ch, Owner: repo, IPSalt: []byte(salt),
		}),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  time.Minute,
	}

	srv.Handler = httpapi.WithReadiness(srv.Handler, pool.Ping)

	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", srv.Addr)
	go httpapi.ServeMetrics(":9090")

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
