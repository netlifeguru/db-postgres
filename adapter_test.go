package postgres

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/netlifeguru/mapper"
)

type adapterTestRows struct {
	fields []pgconn.FieldDescription
	rows   [][]any
	idx    int
	err    error
	closed bool
}

var _ pgx.Rows = (*adapterTestRows)(nil)

func (r *adapterTestRows) Close()                                       { r.closed = true }
func (r *adapterTestRows) Err() error                                   { return r.err }
func (r *adapterTestRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *adapterTestRows) FieldDescriptions() []pgconn.FieldDescription { return r.fields }

func (r *adapterTestRows) Next() bool {
	if r.idx >= len(r.rows) {
		return false
	}
	r.idx++
	return true
}

func (r *adapterTestRows) Scan(dest ...any) error {
	if r.idx == 0 || r.idx > len(r.rows) {
		return errors.New("scan called without current row")
	}

	row := r.rows[r.idx-1]
	if len(dest) != len(row) {
		return errors.New("destination count mismatch")
	}

	for i := range dest {
		switch d := dest[i].(type) {
		case *any:
			*d = row[i]
		case *int64:
			v, ok := row[i].(int64)
			if !ok {
				return errors.New("expected int64")
			}
			*d = v
		case *string:
			v, ok := row[i].(string)
			if !ok {
				return errors.New("expected string")
			}
			*d = v
		default:
			return errors.New("unsupported destination type")
		}
	}

	return nil
}

func (r *adapterTestRows) Values() ([]any, error) {
	if r.idx == 0 || r.idx > len(r.rows) {
		return nil, errors.New("values called without current row")
	}

	row := r.rows[r.idx-1]
	out := make([]any, len(row))
	copy(out, row)
	return out, nil
}

func (r *adapterTestRows) RawValues() [][]byte { return nil }
func (r *adapterTestRows) Conn() *pgx.Conn     { return nil }

func TestAdaptRowsImplementsMapperRows(t *testing.T) {
	t.Parallel()

	rows := adaptRows(&adapterTestRows{})
	var _ mapper.Rows = rows
}

func TestAdaptRowsColumns(t *testing.T) {
	t.Parallel()

	rows := adaptRows(&adapterTestRows{
		fields: []pgconn.FieldDescription{{Name: "id"}, {Name: "name"}},
	})

	got, err := rows.Columns()
	if err != nil {
		t.Fatalf("Columns returned error: %v", err)
	}

	want := []string{"id", "name"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected columns %#v, got %#v", want, got)
	}
}

func TestRowsAdapterColumnsReturnsCopy(t *testing.T) {
	t.Parallel()

	rows := adaptRows(&adapterTestRows{
		fields: []pgconn.FieldDescription{{Name: "id"}, {Name: "name"}},
	})

	first, err := rows.Columns()
	if err != nil {
		t.Fatalf("Columns returned error: %v", err)
	}
	first[0] = "changed"

	second, err := rows.Columns()
	if err != nil {
		t.Fatalf("Columns returned error: %v", err)
	}

	want := []string{"id", "name"}
	if !reflect.DeepEqual(second, want) {
		t.Fatalf("expected columns copy %#v, got %#v", want, second)
	}
}

func TestRowsAdapterNextScanErrClose(t *testing.T) {
	t.Parallel()

	src := &adapterTestRows{
		fields: []pgconn.FieldDescription{{Name: "id"}, {Name: "name"}},
		rows: [][]any{
			{int64(1), "Martin"},
			{int64(2), "Peter"},
		},
	}

	rows := adaptRows(src)

	if !rows.Next() {
		t.Fatalf("expected first row")
	}

	var id int64
	var name string
	if err := rows.Scan(&id, &name); err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if id != 1 || name != "Martin" {
		t.Fatalf("unexpected first row: id=%d name=%q", id, name)
	}

	if !rows.Next() {
		t.Fatalf("expected second row")
	}

	if err := rows.Scan(&id, &name); err != nil {
		t.Fatalf("Scan returned error: %v", err)
	}

	if id != 2 || name != "Peter" {
		t.Fatalf("unexpected second row: id=%d name=%q", id, name)
	}

	if rows.Next() {
		t.Fatalf("expected no more rows")
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("expected nil rows.Err, got %v", err)
	}

	if err := rows.Close(); err != nil {
		t.Fatalf("Close returned error: %v", err)
	}

	if !src.closed {
		t.Fatalf("expected underlying rows to be closed")
	}
}

func TestRowsAdapterScanError(t *testing.T) {
	t.Parallel()

	rows := adaptRows(&adapterTestRows{
		fields: []pgconn.FieldDescription{{Name: "id"}},
		rows:   [][]any{{"not-int64"}},
	})

	if !rows.Next() {
		t.Fatalf("expected first row")
	}

	var id int64
	if err := rows.Scan(&id); err == nil {
		t.Fatalf("expected scan error")
	}
}

func TestRowsAdapterErr(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("rows failed")
	rows := adaptRows(&adapterTestRows{err: wantErr})

	if !errors.Is(rows.Err(), wantErr) {
		t.Fatalf("expected rows error %v, got %v", wantErr, rows.Err())
	}
}
