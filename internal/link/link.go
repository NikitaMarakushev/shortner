package link

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"time"
)

var (
	ErrNotFound     = errors.New("link not found")
	ErrExpired      = errors.New("link expired")
	ErrCodeTaken    = errors.New("code already taken")
	ErrInvalidURL   = errors.New("invalid url")
	ErrInvalidAlias = errors.New("invalid alias")
	ErrInvalidTTL   = errors.New("expires_at must be in the future")
)

type Link struct {
	UserID      int64      `json:"-"`
	Code        string     `json:"code"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Repository interface {
	Create(ctx context.Context, l *Link) error
	GetByCode(ctx context.Context, code string) (*Link, error)
	Deactivate(ctx context.Context, userID int64, code string) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

const (
	alphabet   = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	codeLength = 7
	maxRetries = 5
)

var (
	aliasRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)
	reserved = map[string]bool{"api": true, "healthz": true, "readyz": true}
)

func (s *Service) Create(ctx context.Context, userID int64, rawURL, alias string, expiresAt *time.Time) (*Link, error) {
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(rawURL) > 2048 {
		return nil, ErrInvalidURL
	}
	if expiresAt != nil && !expiresAt.After(s.now()) {
		return nil, ErrInvalidTTL
	}
	l := &Link{UserID: userID, Code: alias, OriginalURL: rawURL, ExpiresAt: expiresAt}

	if alias != "" {
		if !aliasRe.MatchString(alias) || reserved[alias] {
			return nil, ErrInvalidAlias
		}
		if err := s.repo.Create(ctx, l); err != nil {
			return nil, err
		}
		return l, nil
	}

	for range maxRetries {
		if l.Code, err = generateCode(); err != nil {
			return nil, err
		}
		err = s.repo.Create(ctx, l)
		if err == nil {
			return l, nil
		}
		if !errors.Is(err, ErrCodeTaken) {
			return nil, err
		}
	}
	return nil, fmt.Errorf("generate unique code: %w", err)
}

func (s *Service) Resolve(ctx context.Context, code string) (*Link, error) {
	l, err := s.repo.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if l.ExpiresAt != nil && !l.ExpiresAt.After(s.now()) {
		return nil, ErrExpired
	}
	return l, nil
}

func generateCode() (string, error) {
	b := make([]byte, codeLength)
	size := big.NewInt(int64(len(alphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, size)
		if err != nil {
			return "", fmt.Errorf("random: %w", err)
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}

func (s *Service) Deactivate(ctx context.Context, userID int64, code string) error {
	return s.repo.Deactivate(ctx, userID, code)
}
