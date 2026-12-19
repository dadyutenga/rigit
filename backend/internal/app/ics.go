package app

import "github.com/dadi/rigit/internal/ids"
import "github.com/jackc/pgx/v5/pgtype"

func idsSafe(id pgtype.UUID) string {
	return ids.String(id)
}
