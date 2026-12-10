package sqlite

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
		if strings.Contains(statement, "$1") {
			t.Errorf("%s should use ? placeholders, got %q", name, statement)
		}
	}
}

func TestQueriesUseQuestionMarkPlaceholders(t *testing.T) {
	q := Queries{}

	if !strings.Contains(q.InsertTicket(), "?") {
		t.Error("InsertTicket should use ? placeholders")
	}
	if !strings.Contains(q.SelectTicketByToken(), "?") {
		t.Error("SelectTicketByToken should use ? placeholders")
	}
}

func TestSearchTicketsConcatenatesTerm(t *testing.T) {
	got := Queries{}.SearchTickets("needle")

	if !strings.Contains(got, "needle") {
		t.Errorf("SearchTickets = %q, want the term concatenated", got)
	}
	if strings.Contains(got, "?") {
		t.Error("SearchTickets should concatenate the term, not use a placeholder")
	}
}

func TestColumnExists(t *testing.T) {
	got := Queries{}.ColumnExists("operators")

	if !strings.Contains(got, "pragma_table_info") {
		t.Errorf("ColumnExists = %q, want pragma_table_info", got)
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
	if !strings.Contains(joined, "AUTOINCREMENT") {
		t.Error("SQLite schema should use AUTOINCREMENT")
	}
	if !strings.Contains(joined, "DATETIME") {
		t.Error("SQLite schema should use DATETIME")
	}
	if strings.Contains(joined, "BIGSERIAL") {
		t.Error("SQLite schema should not use BIGSERIAL")
	}
}
