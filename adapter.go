package postgres

import (
	"github.com/jackc/pgx/v5"
	"github.com/netlifeguru/mapper"
)

type rowsAdapter struct {
	rows pgx.Rows
	cols []string
}

func adaptRows(rows pgx.Rows) mapper.Rows {
	fds := rows.FieldDescriptions()

	cols := make([]string, len(fds))
	for i, fd := range fds {
		cols[i] = fd.Name
	}

	return rowsAdapter{
		rows: rows,
		cols: cols,
	}
}

func (r rowsAdapter) Next() bool {
	return r.rows.Next()
}

func (r rowsAdapter) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r rowsAdapter) Err() error {
	return r.rows.Err()
}

func (r rowsAdapter) Close() error {
	r.rows.Close()
	return nil
}

func (r rowsAdapter) Columns() ([]string, error) {
	out := make([]string, len(r.cols))
	copy(out, r.cols)

	return out, nil
}
