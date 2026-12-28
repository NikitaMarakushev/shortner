package link

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	collisions int
	stored     *Link
}

func (f *fakeRepo) Create(_ context.Context, l *Link) error {
	if f.collisions > 0 {
		f.collisions--
		return ErrCodeTaken
	}
	f.stored = l
	return nil
}

func (f *fakeRepo) GetByCode(context.Context, string) (*Link, error) {
	if f.stored == nil {
		return nil, ErrNotFound
	}
	return f.stored, nil
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name, url, alias string
		collisions       int
		want             error
	}{
		{name: "ok", url: "https://go.dev"},
		{name: "retry", url: "https://go.dev", collisions: 2},
		{name: "exhausted", url: "https://go.dev", collisions: maxRetries, want: ErrCodeTaken},
		{name: "bad scheme", url: "javascript:alert(1)", want: ErrInvalidURL},
		{name: "reserved", url: "https://go.dev", alias: "api", want: ErrInvalidAlias},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(&fakeRepo{collisions: tt.collisions})
			_, err := s.Create(context.Background(), 1, tt.url, tt.alias, nil)
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestResolveExpired(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	s := NewService(&fakeRepo{stored: &Link{ExpiresAt: &past}})
	if _, err := s.Resolve(context.Background(), "x"); !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v, want %v", err, ErrExpired)
	}
}
