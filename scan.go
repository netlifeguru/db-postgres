package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/netlifeguru/db"
	"github.com/netlifeguru/mapper"
)

func (c *Connect) QueryCtx(ctx context.Context, query db.Query, each func(row map[string]any) error) error {
	if each == nil {
		return db.ErrNilEachCallback
	}

	sqlRows, err := c.queryRows(ctx, query)
	if err != nil {
		return err
	}
	defer sqlRows.Close()

	return mapper.ScanMapRows(adaptRows(sqlRows), each)
}

func (c *Connect) queryRows(ctx context.Context, query db.Query) (pgx.Rows, error) {
	if c.TX == nil {
		_, dbConn := c.Connection()
		if dbConn == nil {
			return nil, db.ErrNoConnection
		}
		return dbConn.Query(ctx, query.SQL, query.Args...)
	}

	tx, ok := c.TX.(pgx.Tx)
	if !ok {
		return nil, db.ErrMissingTx
	}
	return tx.Query(ctx, query.SQL, query.Args...)
}
