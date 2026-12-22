package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dadyutenga/rigit/internal/database/sqlcdb"
	njiwamail "github.com/dadyutenga/rigit/internal/mail"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSetupComplete      = errors.New("setup already complete")
	ErrValidation         = errors.New("validation error")
	ErrResetUnavailable   = errors.New("password reset unavailable")
	ErrInvalidResetToken  = errors.New("invalid reset token")
)

const passwordResetTTL = 30 * time.Minute

type Service struct {
	pool      *pgxpool.Pool
	q         *sqlcdb.Queries
	ttl       time.Duration
	mail       *njiwamail.Client
	publicURL  string
	setupHash  string
	setupToken string
}

func NewService(pool *pgxpool.Pool, ttl time.Duration) *Service {
	return &Service{
		pool: pool,
		q:    sqlcdb.New(pool),
		ttl:  ttl,
	}
}

func (s *Service) ConfigureMail(client *njiwamail.Client, publicURL string) {
	s.mail = client
	s.publicURL = strings.TrimRight(strings.TrimSpace(publicURL), "/")
}

func (s *Service) NeedsSetup(ctx context.Context) (bool, error) {
	count, err := s.q.CountUsers(ctx)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func (s *Service) Bootstrap(ctx context.Context, email, password string) error {
	needsSetup, err := s.NeedsSetup(ctx)
	if err != nil {
		return err
	}
	if !needsSetup {
		return nil
	}
	if email == "" || password == "" {
		return nil
	}
	_, err = s.CreateOwner(ctx, email, password)
	return err
}

func (s *Service) PrepareSetupToken(ctx context.Context, configured string) (string, error) {
	needsSetup, err := s.NeedsSetup(ctx)
	if err != nil {
		return "", err
	}
	if !needsSetup {
		s.setupHash = ""
		s.setupToken = ""
		_, _ = s.pool.Exec(ctx, `DELETE FROM instance_setup`)
		return "", nil
	}
	configured = strings.TrimSpace(configured)
	if configured != "" {
		s.setupToken = configured
		s.setupHash = HashToken(configured)
	} else {
		raw, hash, err := NewToken()
		if err != nil {
			return "", err
		}
		s.setupToken = raw
		s.setupHash = hash
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO instance_setup (id, token_hash) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET token_hash = EXCLUDED.token_hash, created_at = NOW()`, s.setupHash)
	if err != nil {
		return "", err
	}
	return s.setupToken, nil
}

func (s *Service) SetupTokenMatches(raw string) bool {
	if s.setupHash == "" {
		return false
	}
	return subtleCompare(HashToken(strings.TrimSpace(raw)), s.setupHash)
}

func (s *Service) CreateOwner(ctx context.Context, email, password string) (sqlcdb.User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return sqlcdb.User{}, err
	}
	if err := validatePassword(password); err != nil {
		return sqlcdb.User{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return sqlcdb.User{}, err
	}
	defer tx.Rollback(ctx)

	q := s.q.WithTx(tx)
	count, err := q.CountUsers(ctx)
	if err != nil {
		return sqlcdb.User{}, err
	}
	if count > 0 {
		return sqlcdb.User{}, ErrSetupComplete
	}

	hash, err := HashPassword(password)
	if err != nil {
		return sqlcdb.User{}, err
	}

	user, err := q.CreateUser(ctx, sqlcdb.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
	})
	if err != nil {
		return sqlcdb.User{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlcdb.User{}, err
	}
	s.setupHash = ""
	s.setupToken = ""
	_, _ = s.pool.Exec(ctx, `DELETE FROM instance_setup`)
	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (sqlcdb.User, string, time.Time, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return sqlcdb.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	user, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlcdb.User{}, "", time.Time{}, ErrInvalidCredentials
		}
		return sqlcdb.User{}, "", time.Time{}, err
	}

	ok, err := VerifyPassword(password, user.PasswordHash)
	if err != nil || !ok {
		return sqlcdb.User{}, "", time.Time{}, ErrInvalidCredentials
	}

	raw, hash, err := NewToken()
	if err != nil {
		return sqlcdb.User{}, "", time.Time{}, err
	}
	expires := time.Now().UTC().Add(s.ttl)
	_, err = s.q.CreateSession(ctx, sqlcdb.CreateSessionParams{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	})
	if err != nil {
		return sqlcdb.User{}, "", time.Time{}, err
	}
	return user, raw, expires, nil
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.q.DeleteSessionByTokenHash(ctx, HashToken(rawToken))
}

func (s *Service) UserFromSession(ctx context.Context, rawToken string) (User, error) {
	if rawToken == "" {
		return User{}, ErrInvalidCredentials
	}
	session, err := s.q.GetSessionByTokenHash(ctx, HashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}
	return User{ID: session.UserID, Email: session.Email}, nil
}

func (s *Service) UserFromAPIToken(ctx context.Context, rawToken string) (User, error) {
	if rawToken == "" {
		return User{}, ErrInvalidCredentials
	}
	token, err := s.q.GetAPITokenByHash(ctx, HashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}
	if token.ExpiresAt.Valid && !token.ExpiresAt.Time.After(time.Now()) {
		return User{}, ErrInvalidCredentials
	}
	_ = s.q.TouchAPIToken(ctx, token.ID)
	scopes := token.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read", "capture:write"}
	}
	return User{ID: token.UserID, Email: token.Email, Scopes: scopes, TokenAuth: true}, nil
}

func (s *Service) DeleteExpiredSessions(ctx context.Context) error {
	return s.q.DeleteExpiredSessions(ctx)
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	if s.mail == nil || !s.mail.Ready() || s.publicURL == "" {
		return ErrResetUnavailable
	}
	email, err := normalizeEmail(email)
	if err != nil {
		return err
	}

	user, err := s.q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	if err := s.q.InvalidatePasswordResetsForUser(ctx, user.ID); err != nil {
		return err
	}
	raw, hash, err := NewToken()
	if err != nil {
		return err
	}
	expires := time.Now().UTC().Add(passwordResetTTL)
	if _, err := s.q.CreatePasswordReset(ctx, sqlcdb.CreatePasswordResetParams{
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	}); err != nil {
		return err
	}

	resetURL := s.publicURL + "/reset?token=" + raw
	_, err = s.mail.SendPasswordReset(ctx, user.Email, resetURL, int(passwordResetTTL.Minutes()))
	return err
}

func (s *Service) ResetPassword(ctx context.Context, rawToken, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	rawToken = strings.TrimSpace(rawToken)
	if rawToken == "" {
		return ErrInvalidResetToken
	}

	reset, err := s.q.GetPasswordResetByTokenHash(ctx, HashToken(rawToken))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidResetToken
		}
		return err
	}

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	q := s.q.WithTx(tx)
	if err := q.UpdateUserPassword(ctx, sqlcdb.UpdateUserPasswordParams{
		ID:           reset.UserID,
		PasswordHash: hash,
	}); err != nil {
		return err
	}
	if err := q.MarkPasswordResetUsed(ctx, reset.ID); err != nil {
		return err
	}
	if err := q.InvalidatePasswordResetsForUser(ctx, reset.UserID); err != nil {
		return err
	}
	if err := q.DeleteSessionsByUserID(ctx, reset.UserID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func subtleCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func normalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return "", fmt.Errorf("%w: email is required", ErrValidation)
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", fmt.Errorf("%w: email is invalid", ErrValidation)
	}
	return email, nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < 10 {
		return fmt.Errorf("%w: password must be at least 10 characters", ErrValidation)
	}
	return nil
}
