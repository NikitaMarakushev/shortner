package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/segmentio/kafka-go"

	"shortener/internal/analytics"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{os.Getenv("KAFKA_BROKER")},
		GroupID: "clickhouse-writer",
		Topic:   analytics.Topic,
		MaxWait: 500 * time.Millisecond,
	})
	defer r.Close()
	ch := analytics.NewClickHouse(os.Getenv("CLICKHOUSE_URL"),
		os.Getenv("CLICKHOUSE_USER"), os.Getenv("CLICKHOUSE_PASSWORD"))

	slog.Info("consumer started")
	for ctx.Err() == nil {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.Error("fetch", "err", err)
				time.Sleep(time.Second)
			}
			continue
		}

		msgs := []kafka.Message{msg}
		batchCtx, cancel := context.WithTimeout(ctx, time.Second)
		for len(msgs) < 500 {
			m, err := r.FetchMessage(batchCtx)
			if err != nil {
				break
			}
			msgs = append(msgs, m)
		}
		cancel()

		clicks := make([]analytics.Click, 0, len(msgs))
		for _, m := range msgs {
			var c analytics.Click
			if err := json.Unmarshal(m.Value, &c); err != nil {
				slog.Warn("bad message skipped", "offset", m.Offset, "err", err)
				continue
			}
			clicks = append(clicks, c)
		}

		for len(clicks) > 0 {
			if err := ch.Insert(ctx, clicks); err == nil {
				break
			} else {
				slog.Error("insert", "err", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
		if err := r.CommitMessages(ctx, msgs...); err != nil {
			slog.Error("commit", "err", err)
		}
	}
}
