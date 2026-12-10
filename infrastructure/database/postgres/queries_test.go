package postgres

import (
	"strings"
	"testing"
)

func TestQueriesReturnSQL(t *testing.T) {
	q := Queries{}

	statements := map[string]string{
		"InsertTicket":           q.InsertTicket(),
		"SelectTicketByToken":    q.SelectTicketByToken(),
		"ListTickets":            q.ListTickets(),
		"SearchTickets":          q.SearchTickets("x"),
		"UpdateTicketStatus":     q.UpdateTicketStatus(),
		"InsertComment":          q.InsertComment(),
		"ListComments":           q.ListComments(),
		"InsertOperator":         q.InsertOperator(),
		"SelectOperatorByEmail":  q.SelectOperatorByEmail(),
		"AuthenticateOperator":   q.AuthenticateOperator("a@b.c", "hash"),
		"SelectOperatorByID":     q.SelectOperatorByID(),
		"ListOperators":          q.ListOperators(),
		"CountOperators":         q.CountOperators(),
		"UpdateOperatorPassword": q.UpdateOperatorPassword(),
		"SetOperatorActive":      q.SetOperatorActive(),
		"InsertSession":          q.InsertSession(),
		"SelectSession":          q.SelectSession(),
		"DeleteSession":          q.DeleteSession(),
	}

	for name, statement := range statements {
		if strings.TrimSpace(statement) == "" {
			t.Errorf("%s returned an empty statement", name)
		}
		if strings.Contains(statement, "?") {
			t.Errorf("%s should use $n placeholders, got %q", name, statement)
		}
	}
}

func TestQueriesUseNumberedPlaceholders(t *testing.T) {
	q := Queries{}

	if !strings.Contains(q.InsertTicket(), "$1") {
		t.Error("InsertTicket should use $1 placeholders")
	}
	if !strings.Contains(q.SelectTicketByToken(), "$1") {
		t.Error("SelectTicketByToken should use $1 placeholders")
	}
}

func TestSearchTicketsConcatenatesTerm(t *testing.T) {
	got := Queries{}.SearchTickets("needle")

	if !strings.Contains(got, "needle") {
		t.Errorf("SearchTickets = %q, want the term concatenated", got)
	}
	if strings.Contains(got, "$1") {
		t.Error("SearchTickets should concatenate the term, not use a placeholder")
	}
}

func TestColumnExists(t *testing.T) {
	got := Queries{}.ColumnExists("operators")

	if !strings.Contains(got, "information_schema.columns") {
		t.Errorf("ColumnExists = %q, want information_schema.columns", got)
	}
	if !strings.Contains(got, "current_schema()") {
		t.Errorf("ColumnExists = %q, want current_schema()", got)
	}
	if !strings.Contains(got, "operators") {
		t.Errorf("ColumnExists = %q, want table name", got)
	}
}

func TestColumnAdditions(t *testing.T) {
	additions := Queries{}.ColumnAdditions()

	if len(additions) != 1 {
		t.Fatalf("len(ColumnAdditions) = %d, want 1", len(additions))
	}
	if additions[0].Table != "operators" || additions[0].Column != "active" {
		t.Errorf("addition = %+v, want operators.active", additions[0])
	}
}

func TestSchema(t *testing.T) {
	schema := Queries{}.Schema()

	if len(schema) != 4 {
		t.Fatalf("len(Schema) = %d, want 4", len(schema))
	}
	joined := strings.Join(schema, "\n")
	if !strings.Contains(joined, "BIGSERIAL") {
		t.Error("Postgres schema should use BIGSERIAL")
	}
	if !strings.Contains(joined, "TIMESTAMPTZ") {
		t.Error("Postgres schema should use TIMESTAMPTZ")
	}
	if strings.Contains(joined, "AUTOINCREMENT") {
		t.Error("Postgres schema should not use AUTOINCREMENT")
	}
}
