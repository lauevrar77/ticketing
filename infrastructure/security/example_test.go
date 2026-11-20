package security_test

import (
	"fmt"

	"osl.ifapme.be/infrastructure/security"
)

func ExampleHasher_Verify() {
	// Hachage PBKDF2-HMAC-SHA256 de "secret", sel "0123456789abcdef".
	const encoded = "pbkdf2_sha256$100000$MDEyMzQ1Njc4OWFiY2RlZg$plwZLotEAEMO707yToj/A2wZs5Moai9JwWz+JsVD+Cc"

	hasher := security.NewHasher()
	fmt.Println(hasher.Verify(encoded, "secret"))
	fmt.Println(hasher.Verify(encoded, "wrong"))
	// Output:
	// true
	// false
}
