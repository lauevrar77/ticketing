# Vulnerabilities (pedagogical)

> ⚠️ **This project is a deliberately vulnerable training target.**
> Everything documented here is **intentional**. The application is used as a
> hands-on target in a cybersecurity course; it is **not** production software.
> Do not "fix" these weaknesses on your own — see [`AGENTS.md`](../../AGENTS.md).

Each folder documents one vulnerability: what it is, where it lives, how to
exploit it, what it grants an attacker, and what a correct fix would look like.

## Index

| Vulnerability | Location | Impact | Folder |
|---|---|---|---|
| **SQL injection at login** | `infrastructure/database/sqlite/queries.go`, `infrastructure/database/postgres/queries.go` (`AuthenticateOperator`), `services/auth/auth.go` | Authentication bypass, and arbitrary SQL execution via stacked queries (SQLite) | [`sql-injection/`](sql-injection/README.md) |
| **SQL injection in ticket search (UNION, displayed)** | `infrastructure/database/sqlite/queries.go`, `infrastructure/database/postgres/queries.go` (`SearchTickets`), `services/ticket`, `controllers/ticket` | Read any table on screen (operators, sessions) | [`union-injection/`](union-injection/README.md) |
| **Stored XSS** | `infrastructure/view/view.go` (`safeHTML`), `web/templates/ticket/show.html`, `web/templates/ticket/list.html` | Script execution in the victim's browser; session cookie theft (cookie is not `HttpOnly`) | [`stored-xss/`](stored-xss/README.md) |
| **Unsalted password hashing** | `infrastructure/security/password.go` | Offline brute force and rainbow-table recovery of weak passwords | [`unsalted-hashing/`](unsalted-hashing/README.md) |
| **Broken access control — anonymous comment** | `infrastructure/app/router.go` (`POST /tickets/{token}/comments`), `controllers/ticket` (`AddComment`) | Unauthenticated write; no CSRF protection | [`broken-access-control/`](broken-access-control/README.md) |

A guided, end-to-end scenario chaining them is available in
[`tutorial.md`](tutorial.md).

## Ground rules for the exercises

- Run the app locally only (`make run`), never expose it.
- The default backend is **SQLite** (`config.yaml`). Some attacks behave
  differently on PostgreSQL — this is called out where relevant.
- Everything is on a **separate branch** and delivered through a **draft PR**.
