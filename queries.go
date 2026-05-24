package postgres

import (
	"context"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/netlifeguru/db"
	"github.com/netlifeguru/mapper"
)

func (c *Connect) Exec(q db.Query) (db.Result, error) {
	return c.ExecCtx(context.Background(), q)
}

func (c *Connect) ExecCtx(ctx context.Context, q db.Query) (db.Result, error) {
	if c.TX != nil {
		tx, ok := c.TX.(pgx.Tx)
		if !ok {
			return nil, db.ErrMissingTx
		}

		res, err := tx.Exec(ctx, q.SQL, q.Args...)
		if err != nil {
			slog.Error("db exec failed",
				"err", err,
				"query", q.SQL,
				"params_count", len(q.Args),
				"in_tx", true,
			)
			return nil, err
		}

		return Result{
			lastInsertId: 0,
			rowsAffected: res.RowsAffected(),
		}, nil
	}

	_, dbConn := c.Connection()
	if dbConn == nil {
		return nil, db.ErrNoConnection
	}

	res, err := dbConn.Exec(ctx, q.SQL, q.Args...)
	if err != nil {
		slog.Error("db exec failed",
			"err", err,
			"query", q.SQL,
			"params_count", len(q.Args),
			"in_tx", false,
		)
		return nil, err
	}

	return Result{
		lastInsertId: 0,
		rowsAffected: res.RowsAffected(),
	}, nil
}

func (c *Connect) Query(query db.Query, each func(row map[string]any) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout())
	defer cancel()

	return c.QueryCtx(ctx, query, each)
}

func (c *Connect) QueryRows(ctx context.Context, q db.Query) (mapper.Rows, error) {
	rows, err := c.queryRows(ctx, q)
	if err != nil {
		slog.Error("db query failed",
			"err", err,
			"query", q.SQL,
			"params_count", len(q.Args),
		)
		return nil, err
	}

	return adaptRows(rows), nil
}
