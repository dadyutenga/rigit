package ids

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func Parse(value string) (pgtype.UUID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid id")
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}

func String(id pgtype.UUID) string {
	if !id.Valid {
		return ""
	}
	return uuid.UUID(id.Bytes).String()
}

func OptionalString(id pgtype.UUID) *string {
	if !id.Valid {
		return nil
	}
	value := String(id)
	return &value
}

func Optional(value *string) (pgtype.UUID, error) {
	if value == nil || *value == "" {
		return pgtype.UUID{}, nil
	}
	return Parse(*value)
}
