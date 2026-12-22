package app

import "github.com/dadyutenga/rigit/internal/ids"
import "github.com/jackc/pgx/v5/pgtype"

func idsSafe(id pgtype.UUID) string {
	return ids.String(id)
}
