package utils

import (
	"database/sql"
)

func NullStringToString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}

	return &s.String
}
