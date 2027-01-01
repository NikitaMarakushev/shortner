package analytics

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"
)

const Topic = "clicks"

type Click struct {
	EventID   string `json:"event_id"`
	Code      string `json:"code"`
	TS        int64  `json:"ts"`
	Referrer  string `json:"referrer"`
	UserAgent string `json:"user_agent"`
	IPHash    string `json:"ip_hash"`
}

type Producer struct {
	w      *kafka.Writer
	events chan Click
	stop   chan struct{}
	done   chan struct{}
}

func NewProducer(broker string) *Producer {
	p := &Producer{
		w: &kafka.Writer{
			Addr:         kafka.TCP(broker),
			Topic:        Topic,
			BatchTimeout: 10 * time.Millisecond,
			WriteTimeout: 2 * time.Second,
		},
		events: make(chan Click, 10000),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	go p.run()
	return p
}

func (p *Producer) Track(c Click) {
	select {
	case p.events <- c:
	default:
		slog.Warn("click dropped: buffer full")
		lostClicks.WithLabelValues("buffer_full").Inc()
	}
}

func (p *Producer) run() {
	defer close(p.done)
	for {
		select {
		case c := <-p.events:
			p.send(c)
		case <-p.stop:
			for len(p.events) > 0 {
				p.send(<-p.events)
			}
			return
		}
	}
}

func (p *Producer) send(first Click) {
	batch := []Click{first}
	for len(batch) < 100 && len(p.events) > 0 {
		batch = append(batch, <-p.events)
	}
	msgs := make([]kafka.Message, 0, len(batch))
	for _, c := range batch {
		b, err := json.Marshal(c)
		if err != nil {
			continue
		}
		msgs = append(msgs, kafka.Message{Value: b})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := p.w.WriteMessages(ctx, msgs...); err != nil {
		slog.Error("kafka write", "err", err, "lost", len(msgs))
		lostClicks.WithLabelValues("write_error").Add(float64(len(msgs)))
	}
}

func (p *Producer) Close() {
	close(p.stop)
	select {
	case <-p.done:
	case <-time.After(5 * time.Second):
		slog.Warn("producer flush timeout")
	}
	_ = p.w.Close()
}
