package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/analytics"
	"shortener/internal/auth"
	"shortener/internal/link"
)

type fakeLinks struct{}

func (fakeLinks) Create(context.Context, *link.Link) error        { return nil }
func (fakeLinks) Deactivate(context.Context, int64, string) error { return nil }
func (fakeLinks) GetByCode(_ context.Context, code string) (*link.Link, error) {
	if code != "golang" {
		return nil, link.ErrNotFound
	}
	return &link.Link{Code: code, OriginalURL: "https://go.dev"}, nil
}

type fakeUsers struct{ hash string }

func (f *fakeUsers) Create(_ context.Context, _, hash string) error {
	f.hash = hash
	return nil
}
func (f *fakeUsers) GetByEmail(context.Context, string) (int64, string, error) {
	return 1, f.hash, nil
}

type fakeLimiter struct{ allow bool }

func (f fakeLimiter) Allow(context.Context, string) (bool, error) { return f.allow, nil }

type fakeTracker struct{ clicks int }

func (f *fakeTracker) Track(analytics.Click) { f.clicks++ }

func TestRouter(t *testing.T) {
	ctx := context.Background()
	authSvc := auth.NewService(&fakeUsers{}, []byte("test-secret-test-secret-test-secret"))
	if err := authSvc.Register(ctx, "a@b.com", "password123"); err != nil {
		t.Fatal(err)
	}
	token, err := authSvc.Login(ctx, "a@b.com", "password123")
	if err != nil {
		t.Fatal(err)
	}

	const body = `{"url":"https://go.dev"}`
	tests := []struct {
		name, method, path, body, token string
		limited                         bool
		status, clicks                  int
	}{
		{name: "redirect", method: "GET", path: "/golang", status: 302, clicks: 1},
		{name: "not found", method: "GET", path: "/nope", status: 404},
		{name: "no token", method: "POST", path: "/api/links", body: body, status: 401},
		{name: "created", method: "POST", path: "/api/links", body: body, token: token, status: 201},
		{name: "bad json", method: "POST", path: "/api/links", body: "{", token: token, status: 400},
		{name: "limited", method: "POST", path: "/api/links", body: body, token: token, limited: true, status: 429},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tracker := &fakeTracker{}
			router := NewRouter(link.NewService(fakeLinks{}), authSvc,
				fakeLimiter{allow: !tt.limited},
				Analytics{Tracker: tracker, IPSalt: []byte("salt")})

			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.status {
				t.Fatalf("status %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			if tracker.clicks != tt.clicks {
				t.Fatalf("clicks %d, want %d", tracker.clicks, tt.clicks)
			}
		})
	}
	var _ http.Handler = NewRouter(nil, nil, nil, Analytics{})
}
