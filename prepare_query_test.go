package postgres

import (
	"errors"
	"strings"
	"testing"

	"github.com/netlifeguru/db"
)

func TestAnalyzeSQLCountsPostgresPlaceholders(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	query := "select * from users where id = $1 and email = $2 and active = $3"

	prepared, placeholders, err := c.AnalyzeSQL(query)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if prepared != query {
		t.Fatalf("expected SQL to be unchanged, got %q", prepared)
	}
	if placeholders != 3 {
		t.Fatalf("expected 3 placeholders, got %d", placeholders)
	}
}

func TestAnalyzeSQLUsesHighestPlaceholderNumber(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select $2, $10, $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 10 {
		t.Fatalf("expected highest placeholder 10, got %d", placeholders)
	}
}

func TestAnalyzeSQLNoPlaceholders(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	query := "select * from users"

	prepared, placeholders, err := c.AnalyzeSQL(query)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if prepared != query {
		t.Fatalf("expected SQL to be unchanged, got %q", prepared)
	}
	if placeholders != 0 {
		t.Fatalf("expected 0 placeholders, got %d", placeholders)
	}
}

func TestAnalyzeSQLDoesNotTreatQuestionMarksAsPlaceholders(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	query := "select * from users where id = ? and email = ?"

	prepared, placeholders, err := c.AnalyzeSQL(query)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if prepared != query {
		t.Fatalf("expected SQL to be unchanged, got %q", prepared)
	}
	if placeholders != 0 {
		t.Fatalf("expected 0 placeholders, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInSingleQuotedString(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select '$1 inside string', $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInDoubleQuotedIdentifier(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL(`select "$1 weird column" from users where id = $1`)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInLineComment(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select * from users -- ignored $9\nwhere id = $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInBlockComment(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select * from users /* ignored $9 */ where id = $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInDollarQuotedString(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select $$ ignored $9 $$, $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLIgnoresPlaceholdersInTaggedDollarQuotedString(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select $tag$ ignored $9 $tag$, $1")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLMultipleContexts(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	query := `
select '$9', "$8", $$ dollar $7 $$
from users
where id = $1
  and email = $2
-- ignored $6
/* ignored $5 */
and status = $3
`

	prepared, placeholders, err := c.AnalyzeSQL(query)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if prepared != query {
		t.Fatalf("expected SQL to be unchanged")
	}
	if placeholders != 3 {
		t.Fatalf("expected 3 placeholders, got %d", placeholders)
	}
}

func TestAnalyzeSQLDoubledSingleQuote(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL(`select 'john''s $9 text', $1`)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLDoubledDoubleQuote(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL(`select "hello "" $9 world" from users where id = $1`)
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLLineCommentAtEOF(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, placeholders, err := c.AnalyzeSQL("select * from users where id = $1 -- ignored $9")
	if err != nil {
		t.Fatalf("AnalyzeSQL returned error: %v", err)
	}
	if placeholders != 1 {
		t.Fatalf("expected 1 placeholder, got %d", placeholders)
	}
}

func TestAnalyzeSQLRejectsPlaceholderZero(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, _, err := c.AnalyzeSQL("select $0")
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "invalid Postgres placeholder $0") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAnalyzeSQLUnterminatedSingleQuotedString(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, _, err := c.AnalyzeSQL("select * from users where name = 'john")
	if !errors.Is(err, db.ErrPrepareUnterminatedSingleQuotedString) {
		t.Fatalf("expected ErrPrepareUnterminatedSingleQuotedString, got %v", err)
	}
}

func TestAnalyzeSQLUnterminatedDoubleQuotedIdentifier(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, _, err := c.AnalyzeSQL(`select "name from users`)
	if !errors.Is(err, db.ErrPrepareUnterminatedDoubleQuotedIdent) {
		t.Fatalf("expected ErrPrepareUnterminatedDoubleQuotedIdent, got %v", err)
	}
}

func TestAnalyzeSQLUnterminatedBlockComment(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, _, err := c.AnalyzeSQL("select * from users /* comment $1")
	if !errors.Is(err, db.ErrPrepareUnterminatedBlockComment) {
		t.Fatalf("expected ErrPrepareUnterminatedBlockComment, got %v", err)
	}
}

func TestAnalyzeSQLUnterminatedDollarQuotedString(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	_, _, err := c.AnalyzeSQL("select $tag$ hello $1")
	if !errors.Is(err, db.ErrPrepareUnterminatedDollarQuotedString) {
		t.Fatalf("expected ErrPrepareUnterminatedDollarQuotedString, got %v", err)
	}
	if !strings.Contains(err.Error(), "$tag$") {
		t.Fatalf("expected dollar tag in error, got %v", err)
	}
}

func TestReadDollarQuoteTag(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sql  string
		want string
		ok   bool
	}{
		{"empty tag", "$$body$$", "$$", true},
		{"named tag", "$tag$body$tag$", "$tag$", true},
		{"underscore tag", "$_tag$body$_tag$", "$_tag$", true},
		{"digit start invalid", "$1tag$body$1tag$", "", false},
		{"missing close", "$tag body", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := readDollarQuoteTag(tt.sql, 0)
			if ok != tt.ok {
				t.Fatalf("expected ok=%v, got %v", tt.ok, ok)
			}
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestSelectSQL(t *testing.T) {
	t.Parallel()

	c := &Connect{}
	got := c.SelectSQL(db.DialectSQL{
		Postgres: "select $1",
		Mysql:    "select ?",
		Scylla:   "select scylla",
	})
	if got != "select $1" {
		t.Fatalf("expected postgres SQL, got %q", got)
	}
}
