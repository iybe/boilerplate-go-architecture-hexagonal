package bun

import (
	"database/sql"
	"errors"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func GetBun(conn *sql.DB) bun.IDB {
	db := bun.NewDB(conn, pgdialect.New())
	err := db.Ping()
	if err != nil {
		panic(errors.Join(errors.New("error in get bun"), err))
	}

	return db
}
