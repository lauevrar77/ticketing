# SQL injection — ticket search (UNION, displayed result)

## What it is

The operator ticket search builds its SQL query by **string concatenation** and
**renders the result rows** in the ticket list. Any quote in the search term
breaks out of the string literal, so an attacker can append a `UNION SELECT`
that pulls data from **another table** and have it displayed on the page.

Unlike the login query (see [`../sql-injection/`](../sql-injection/README.md)),
whose result is never rendered, this one is a **displayed** injection: whatever
the injected `SELECT` returns ends up on screen.

## Where

- `services/ticket/ticket.go` — `Search` forwards the term to the repository.
- `controllers/ticket/ticket.go` — `ListTickets` reads the `q` query parameter
  and calls `Search` when it is not empty, then renders the list.
- `infrastructure/database/ticket.go` — `Store.SearchTickets` runs the query.
- `infrastructure/database/sqlite/queries.go` and
  `infrastructure/database/postgres/queries.go` — `SearchTickets` concatenates
  the term:

```go
return `SELECT id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at
        FROM tickets WHERE title LIKE '%` + term + `%' ORDER BY created_at DESC, id DESC`
```

The search box is **visible above the ticket list** at `/tickets`, behind the
operator session: reach it first with the login SQL injection
([`../sql-injection/`](../sql-injection/README.md)).

## How to exploit

Type a payload in the search field (or send it as `q` on `GET /tickets`).

### Column count

The base query returns **9 columns**, in this order:

`id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at`

A `UNION SELECT` payload must therefore produce **9 compatible columns**. The
exfiltrated value has to land in a **displayed** column — `title` and
`description` are rendered (unescaped, see
[`../stored-xss/`](../stored-xss/README.md)).

### Example — dump the operator credentials

```
%' UNION SELECT 1, 'x', password_hash, email, '', '', 'new', '2026-01-01 00:00:00', '2026-01-01 00:00:00' FROM operators --
```

Each operator row is displayed as a ticket whose "title" is the `password_hash`
and whose "description" is the `email`. Because the hashes are unsalted SHA-256
([`../unsalted-hashing/`](../unsalted-hashing/README.md)), they can be cracked
offline.

> Payload shape (both backends): the `LIKE '%...%'` needs a leading `%` to close
> the wildcard, and `--` comments out the trailing `%' ORDER BY ...`.

## Backend note

| Backend | Behaviour |
|---|---|
| **SQLite** (`modernc.org/sqlite`, default) | `UNION` works; stacked queries (`;`) also work (see the login SQLi) |
| **PostgreSQL** (`pgx`) | `UNION` works; stacked queries are rejected. Literal values must match the column types (`id`/`BIGINT`, `created_at`/`TIMESTAMPTZ`, …) |

## Impact

- **Read access to any table** reachable by the DB user: operators (emails,
  password hashes), sessions (session tokens), etc.
- Combined with [`../unsalted-hashing/`](../unsalted-hashing/README.md), it
  yields account takeover.

## Expected fix

Use a parameterized query and never concatenate the term:

```go
row, err := db.QueryContext(ctx,
    "SELECT id, public_token, title, description, reporter_name, reporter_email, status, created_at, updated_at FROM tickets WHERE title LIKE ? ORDER BY created_at DESC, id DESC",
    "%"+term+"%")
```

On PostgreSQL the placeholder is `$1`. Escaping `%`/`_` in the term is also
recommended.
