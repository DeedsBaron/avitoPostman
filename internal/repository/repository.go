package repository

import (
	"context"
	"database/sql"
)

const (
	favouriteTable = "favourite"
	historyTable   = "history"
)

type dbGetter interface {
	GetDb(ctx context.Context) *sql.DB
}

type Repo struct {
	dbGetter
}

func NewRepo(getter dbGetter) Repo {
	return Repo{
		dbGetter: getter,
	}
}
