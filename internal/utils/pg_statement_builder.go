package utils

import (
	sq "github.com/Masterminds/squirrel"
)

func PgQb() sq.StatementBuilderType {
	return sq.StatementBuilder.PlaceholderFormat(sq.Dollar)
}
