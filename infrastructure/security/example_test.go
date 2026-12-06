package security_test

import (
	"fmt"

	"osl.ifapme.be/infrastructure/security"
)

func ExampleHasher_Verify() {
	// Empreinte SHA-256 non salée de "secret".
	const encoded = "2bb80d537b1da3e38bd30361aa855686bde0eacd7162fef6a25fe97bf527a25b"

	hasher := security.NewHasher()
	fmt.Println(hasher.Verify(encoded, "secret"))
	fmt.Println(hasher.Verify(encoded, "wrong"))
	// Output:
	// true
	// false
}
