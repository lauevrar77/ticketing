package models

import "testing"

func TestOperatorFullName(t *testing.T) {
	tests := []struct {
		name string
		op   Operator
		want string
	}{
		{name: "first and last", op: Operator{FirstName: "Ada", LastName: "Lovelace"}, want: "Ada Lovelace"},
		{name: "first only", op: Operator{FirstName: "Ada"}, want: "Ada"},
		{name: "last only", op: Operator{LastName: "Lovelace"}, want: "Lovelace"},
		{name: "empty", op: Operator{}, want: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.op.FullName(); got != tc.want {
				t.Errorf("FullName = %q, want %q", got, tc.want)
			}
		})
	}
}
