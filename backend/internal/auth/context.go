package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
)

type contextKey string

const userContextKey contextKey = "auth_user"

type User struct {
	ID        pgtype.UUID
	Email     string
	Scopes    []string
	TokenAuth bool
}

func (u User) Allows(scope string) bool {
	if !u.TokenAuth {
		return true
	}
	for _, item := range u.Scopes {
		if item == scope || item == "*" {
			return true
		}
	}
	return false
}

func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

func UserFromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(userContextKey).(User)
	return user, ok
}
