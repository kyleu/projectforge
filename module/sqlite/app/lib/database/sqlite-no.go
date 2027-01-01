//go:build !(darwin || (linux && (386 || amd64 || arm || arm64 || riscv64)) || (windows && amd64))

package database

import (
	"context"

	"github.com/pkg/errors"

	"{{{ .Package }}}/app/util"
)

const SQLiteEnabled = false

var TypeSQLite = &DBType{Key: "sqlite", Title: "SQLite", Quote: `"`, Placeholder: "$", SupportsReturning: true}

func OpenSQLiteDatabase(ctx context.Context, key string, params *SQLiteParams, logger util.Logger) (*Service, error) {
	return nil, errors.New("SQLite is not enabled in this build")
}
