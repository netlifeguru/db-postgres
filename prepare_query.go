package postgres

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/netlifeguru/db"
)

func (c *Connect) AnalyzeSQL(sql string) (prepared string, placeholders int, err error) {
	inSingle, inDouble := false, false
	inLineComment, inBlockComment := false, false
	var dollarTag string

	i := 0
	for i < len(sql) {
		ch := sql[i]

		if inLineComment {
			if ch == '\n' {
				inLineComment = false
			}
			i++
			continue
		}

		if inBlockComment {
			if ch == '*' && i+1 < len(sql) && sql[i+1] == '/' {
				i += 2
				inBlockComment = false
				continue
			}
			i++
			continue
		}

		if dollarTag != "" {
			if ch == '$' && strings.HasPrefix(sql[i:], dollarTag) {
				i += len(dollarTag)
				dollarTag = ""
				continue
			}

			i++
			continue
		}

		if !inSingle && !inDouble {
			if ch == '-' && i+1 < len(sql) && sql[i+1] == '-' {
				inLineComment = true
				i += 2
				continue
			}

			if ch == '/' && i+1 < len(sql) && sql[i+1] == '*' {
				inBlockComment = true
				i += 2
				continue
			}

			if ch == '$' {
				if i+1 < len(sql) && isDigit(sql[i+1]) {
					j := i + 1

					for j < len(sql) && isDigit(sql[j]) {
						j++
					}

					n, parseErr := strconv.Atoi(sql[i+1 : j])
					if parseErr != nil {
						return sql, placeholders, fmt.Errorf(
							"invalid Postgres placeholder near position %d: %w",
							i,
							parseErr,
						)
					}

					if n == 0 {
						return sql, placeholders, fmt.Errorf(
							"invalid Postgres placeholder $0 near position %d",
							i,
						)
					}

					if n > placeholders {
						placeholders = n
					}

					i = j
					continue
				}

				if tag, ok := readDollarQuoteTag(sql, i); ok {
					dollarTag = tag
					i += len(tag)
					continue
				}
			}
		}

		if ch == '\'' && !inDouble {
			if inSingle {
				if i+1 < len(sql) && sql[i+1] == '\'' {
					i += 2
					continue
				}

				inSingle = false
			} else {
				inSingle = true
			}

			i++
			continue
		}

		if ch == '"' && !inSingle {
			if inDouble {
				if i+1 < len(sql) && sql[i+1] == '"' {
					i += 2
					continue
				}

				inDouble = false
			} else {
				inDouble = true
			}

			i++
			continue
		}

		i++
	}

	switch {
	case inSingle:
		err = fmt.Errorf("%w near position %d", db.ErrPrepareUnterminatedSingleQuotedString, i)
	case inDouble:
		err = fmt.Errorf("%w near position %d", db.ErrPrepareUnterminatedDoubleQuotedIdent, i)
	case inBlockComment:
		err = fmt.Errorf("%w near position %d", db.ErrPrepareUnterminatedBlockComment, i)
	case dollarTag != "":
		err = fmt.Errorf("%w (%s) near position %d", db.ErrPrepareUnterminatedDollarQuotedString, dollarTag, i)
	}

	return sql, placeholders, err
}

func readDollarQuoteTag(sql string, i int) (string, bool) {
	if i >= len(sql) || sql[i] != '$' {
		return "", false
	}

	j := i + 1

	if j < len(sql) && sql[j] == '$' {
		return "$$", true
	}

	if j >= len(sql) || !isIdentStart(sql[j]) {
		return "", false
	}

	j++

	for j < len(sql) && isIdentPart(sql[j]) {
		j++
	}

	if j < len(sql) && sql[j] == '$' {
		return sql[i : j+1], true
	}

	return "", false
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isIdentStart(ch byte) bool {
	return ch == '_' ||
		(ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z')
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || isDigit(ch)
}

func (c *Connect) SelectSQL(q db.DialectSQL) string {
	return q.Postgres
}
