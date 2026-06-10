# Contributing to netlifeguru/db-postgres

Hello! 👋 Thanks for your interest in contributing to the `db-postgres` project.

The project provides the PostgreSQL driver integration for [`github.com/netlifeguru/db`](https://github.com/netlifeguru/db).

These guidelines help keep PostgreSQL behavior, shared DB compatibility, tests, and documentation consistent.

---

## 🐛 Reporting Issues

If you find a bug or have a feature suggestion, use the [GitHub Issues](https://github.com/netlifeguru/db-postgres/issues) tab.

When reporting an issue, include:

* A clear description of the problem.
* A minimal example that reproduces the issue.
* What you expected to happen.
* What actually happened.
* The complete error message.
* Your operating system.
* Your Go version.
* Your PostgreSQL version.
* The `db` and `db-postgres` package versions.
* Relevant SQL, configuration, or connection settings.

Remove passwords, connection strings, certificates, tokens, and production data before posting an issue.

---

## 📦 Pull Requests

> **Note:** Do not create pull requests directly against the `main` branch.
> Create a feature or fix branch first, such as `fix/returning-result` or `feat/pool-config`.

Pull requests should:

* Include tests for new functionality and bug fixes.
* Reference the related issue, if one exists.
* Be clearly named and scoped.
* Keep changes focused.
* Avoid mixing unrelated updates.
* Preserve compatibility with `github.com/netlifeguru/db`.
* Update documentation and examples when public behavior changes.

Changes should consider their effect on:

* PostgreSQL connection pools
* transactions
* placeholder handling
* SQL analysis
* `INSERT ... RETURNING`
* rows affected
* dialect SQL selection
* row scanning
* context cancellation
* connection sharing and lifecycle

---

## 🌿 Branch Names

Use short, descriptive branch names.

Examples:

```text
feat/returning-helper
fix/pool-reference-count
fix/dollar-quoted-sql
docs/connection-config
test/transaction-rollback
refactor/query-rows
```

Recommended prefixes include:

* `feat/`
* `fix/`
* `docs/`
* `test/`
* `refactor/`
* `chore/`

---

## ✏️ Commit Messages

Use conventional commit messages.

Supported prefixes include:

* `feat:` – new functionality
* `fix:` – bug fixes
* `docs:` – documentation changes
* `test:` – new or updated tests
* `refactor:` – internal code restructuring
* `chore:` – maintenance and dependency updates
* `style:` – formatting-only changes
* `perf:` – performance improvements
* `ci:` – CI/CD changes
* `build:` – build or dependency changes
* `revert:` – reverting a previous change

Examples:

```text
feat: support insert returning result
```

```text
fix: ignore placeholders inside dollar-quoted strings
```

```text
test: add transaction rollback coverage
```

Each commit should represent one meaningful change.

---

## 🧪 Testing

Run the full test suite before submitting a pull request:

```bash
go test ./...
```

Disable cached results when verifying a change:

```bash
go test -count=1 ./...
```

For concurrency-sensitive changes, also run:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

Driver-specific changes may require integration tests against PostgreSQL.

Tests should cover:

* successful connections
* invalid configuration
* connection pool lifecycle
* shared pool reference counting
* transactions
* commit and rollback
* query execution
* row scanning
* context cancellation
* placeholder detection
* quoted strings and identifiers
* SQL comments
* dollar-quoted strings
* `INSERT ... RETURNING`
* rows affected
* empty queries
* missing connections

---

## 🐘 PostgreSQL-Specific Behavior

Contributions should preserve PostgreSQL-specific behavior explicitly.

Important PostgreSQL characteristics include:

* numbered placeholders such as `$1`, `$2`, and `$3`
* `INSERT ... RETURNING`
* dollar-quoted strings
* double-quoted identifiers
* PostgreSQL transactions
* `pgx` and `pgxpool` behavior
* runtime parameters such as `TimeZone`
* PostgreSQL SSL modes
* context-aware query execution

Do not simplify PostgreSQL behavior in a way that breaks valid SQL syntax or returning statements.

---

## 🔢 Placeholder Analysis

Changes to SQL analysis must correctly handle PostgreSQL placeholders.

The analyzer should distinguish placeholders from content inside:

* single-quoted strings
* double-quoted identifiers
* line comments
* block comments
* dollar-quoted strings

Examples that must not be treated as placeholders:

```sql
SELECT '$1'
```

```sql
SELECT "$1"
```

```sql
SELECT $$ value $1 $$
```

```sql
-- $1
SELECT 1
```

Valid placeholders should be numbered from `$1`.

`$0` is invalid.

Changes in this area must include focused tests.

---

## ↩️ INSERT ... RETURNING

PostgreSQL commonly returns generated values through `RETURNING`.

Example:

```sql
INSERT INTO users (name, email)
VALUES ($1, $2)
RETURNING id
```

Changes involving insert execution must preserve the distinction between:

* inserts without returned rows
* inserts using `RETURNING`
* shared `db.InsertDialect`
* PostgreSQL-specific `db.InsertReturnDialect`

Do not treat a returning insert as a regular execution-only insert.

---

## 🔄 Transactions

Transaction changes should include tests for:

* successful commit
* explicit rollback
* rollback after callback error
* rollback after panic
* invalid transaction handles
* context cancellation
* nested or unsupported transaction behavior

Transaction behavior should remain compatible with the shared `db.Conn` interface.

---

## 🧩 Shared DB Compatibility

This package implements PostgreSQL behavior for `github.com/netlifeguru/db`.

Changes to exported methods or behavior should remain compatible with the shared interfaces, including:

* `db.Conn`
* `db.Querier`
* `db.Execer`
* `db.Transactioner`
* `db.DialectSelector`
* `db.ModelLoader`
* `db.RowsProvider`

Changes to shared interfaces should be coordinated with the main `db` repository.

---

## 🧱 Connection Pools

Pool-related changes should consider:

* default values
* maximum and minimum connections
* connection lifetime
* idle timeout
* health-check period
* connect timeout
* pool sharing
* pool identifiers
* reference counting
* clean shutdown

Conflicting configurations must not silently reuse the same identifier.

Concurrency-sensitive pool changes must be tested with the race detector.

---

## 📚 Documentation and Examples

Public behavior should be documented with practical examples.

Examples are maintained in:

```text
https://github.com/netlifeguru/examples/db/postgresql
```

When changing public behavior, update the relevant examples where applicable, including:

* connection examples
* select helpers
* dialect SQL
* insert returning
* updates and deletes
* transactions
* SQL files
* multi-driver SQL files

---

## 🎨 Code Style

Format Go code before submitting changes:

```bash
gofmt -w .
```

Prefer:

* small functions
* explicit errors
* wrapped errors with useful context
* predictable driver behavior
* focused public APIs
* tests for PostgreSQL-specific syntax

Avoid:

* hidden query rewriting
* silent placeholder changes
* swallowing PostgreSQL errors
* unrelated refactoring
* leaking credentials in logs

---

## 🔐 Security

Do not include credentials, certificates, connection strings, private data, or production records in:

* issues
* tests
* examples
* documentation
* commits

Use synthetic configuration values.

Avoid logging passwords or complete connection strings.

---

## 🙋 Questions

If you are unsure about PostgreSQL behavior, shared DB compatibility, or contribution scope, open an issue or ask in an existing discussion.

Thanks for contributing! 🚀
