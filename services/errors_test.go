package services

import "testing"

func TestBusinessErrorsAreDistinct(t *testing.T) {
	errs := []error{
		ErrNotFound,
		ErrTitleRequired,
		ErrTitleTooLong,
		ErrDescriptionRequired,
		ErrInvalidToken,
		ErrInvalidCredentials,
		ErrInvalidSession,
		ErrInvalidStatus,
		ErrCommentRequired,
		ErrEmailRequired,
		ErrEmailTaken,
		ErrPasswordTooShort,
		ErrSelfDeactivation,
	}

	seen := make(map[string]struct{}, len(errs))
	for _, err := range errs {
		if err == nil {
			t.Fatal("business error must not be nil")
		}
		if _, ok := seen[err.Error()]; ok {
			t.Errorf("duplicate error message %q", err.Error())
		}
		seen[err.Error()] = struct{}{}
	}
}
