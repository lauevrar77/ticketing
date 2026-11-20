package models

import "testing"

func TestStatusValid(t *testing.T) {
	valid := []Status{StatusNew, StatusInProgress, StatusResolved, StatusClosed}
	for _, s := range valid {
		if !s.Valid() {
			t.Errorf("Status(%q).Valid() = false, want true", s)
		}
	}

	if Status("bogus").Valid() {
		t.Errorf("Status(%q).Valid() = true, want false", "bogus")
	}
}
