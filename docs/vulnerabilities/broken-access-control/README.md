# Broken access control — anonymous ticket comment

## What it is

The endpoint that adds a comment to a ticket performs **no authentication** and
**no CSRF check**. Anyone who knows (or guesses) a ticket's public token can
append a comment, without an operator session and without a valid CSRF token.

## Where

- `infrastructure/app/router.go` — the route is registered **without** the
  `auth.RequireOperator` guard:

```go
mux.HandleFunc("POST /tickets/{token}/comments", tickets.AddComment)
```

- `controllers/ticket/ticket.go` — `AddComment` reads `author` and `comment`
  from the form, calls the service, and redirects. It never calls
  `ValidateCSRF`.
- `services/ticket/ticket.go` — `AddComment` resolves the ticket by its token,
  checks that the body is not empty, and persists the comment.
- `infrastructure/database/ticket.go` — `Store.CreateComment` inserts the
  comment alone (no status change).

Compare with the normal flow, where comments are only created through
`POST /tickets/{token}/edit`, which **is** behind `RequireOperator`.

## How to exploit

The ticket's public token is in its URL (`/tickets/<token>`) and the comment
form is public. Simply post:

```
POST /tickets/<token>/comments
Content-Type: application/x-www-form-urlencoded

author=Anonyme&comment=Commentaire%20inject%C3%A9
```

No session cookie, no `csrf_token` field. The comment appears on the public
ticket page.

> Because there is no CSRF token, a third-party page can also submit this form
> on behalf of a visitor (CSRF).

## Impact

- **Unauthenticated write** to the application's data (comments).
- Combined with stored XSS ([`../stored-xss/`](../stored-xss/README.md)) or the
  union injection ([`../union-injection/`](../union-injection/README.md)), it
  lets an attacker pollute a ticket that operators view.

## Expected fix

Require an operator session (the `RequireOperator` guard) and validate the CSRF
token like the other state-changing endpoints:

```go
mux.HandleFunc("POST /tickets/{token}/comments", auth.RequireOperator(tickets.AddComment))
```
