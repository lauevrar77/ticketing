package models_test

import (
	"fmt"
	"time"

	"osl.ifapme.be/models"
)

func ExampleStatus_Valid() {
	fmt.Println(models.StatusNew.Valid())
	fmt.Println(models.Status("bogus").Valid())
	// Output:
	// true
	// false
}

func ExampleOperator_FullName() {
	operator := &models.Operator{FirstName: "Ada", LastName: "Lovelace"}
	fmt.Println(operator.FullName())
	// Output: Ada Lovelace
}

func ExampleSession_Expired() {
	expiresAt := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	session := &models.Session{ExpiresAt: expiresAt}

	fmt.Println(session.Expired(expiresAt.Add(-time.Hour)))
	fmt.Println(session.Expired(expiresAt))
	// Output:
	// false
	// true
}
