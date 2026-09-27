package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Executor struct {
	db DBTX
}

func NewExecutor(
	db DBTX,
) *Executor {
	return &Executor{
		db: db,
	}
}

func (e *Executor) dbtx(
	ctx context.Context,
) DBTX {
	if tx, ok := TransactionFromContext(ctx); ok {
		return tx
	}

	return e.db
}

func (e *Executor) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (pgconn.CommandTag, error) {
	return e.dbtx(ctx).Exec(
		ctx,
		sql,
		args...,
	)
}

func (e *Executor) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) pgx.Row {
	return e.dbtx(ctx).QueryRow(
		ctx,
		sql,
		args...,
	)
}

func (e *Executor) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (pgx.Rows, error) {
	return e.dbtx(ctx).Query(
		ctx,
		sql,
		args...,
	)
}
