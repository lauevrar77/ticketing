# Unsalted password hashing (SHA-256)

## What it is

Operator passwords are stored as an **unsalted SHA-256** digest:

```
sha256("password") = 5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8
```

SHA-256 is a **fast** general-purpose hash, and no per-user salt is used. Both
properties make it unsuitable for passwords:

- **Fast** → an attacker can test billions of guesses per second (GPU).
- **Unsalted** → identical passwords produce identical digests (revealing shared
  passwords), and precomputed **rainbow tables** apply directly.

This is what makes the password comparison possible directly in the SQL query
(see the login SQL injection) — but that convenience is exactly the weakness.

## Where

`infrastructure/security/password.go`:

```go
func (h *Hasher) Hash(plain string) (string, error) {
	return digest(plain), nil // hex(sha256(plain)), no salt
}
```

The digest is stored in `operators.password_hash` and compared by
`AuthenticationOperator` in the login query.

## How to exploit

1. Obtain the hashes. Either read the database directly:

   ```sql
   SELECT email, password_hash FROM operators;
   ```

   or extract them through the login SQL injection.

2. Recover weak passwords **offline** with a wordlist. See
   [`bruteforce.sh`](bruteforce.sh) (documented step by step in
   [`../tutorial.md`](../tutorial.md)):

   ```bash
   ./bruteforce.sh 5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8
   # Found after 1 attempt(s): password
   ```

Because the digest is deterministic, the same script can crack any hash; and
because it is fast, tools like `hashcat`/`john` scale to huge wordlists.

## Impact

- Weak or reused passwords are recovered in seconds once the database leaks.
- No salt means one shared password protects nothing: cracking one row cracks
  every account using the same password.

## Expected fix

Use a **salted, slow** password KDF such as PBKDF2-HMAC-SHA256 (as the project
originally did), bcrypt or Argon2id, and compare in constant time in Go:

```go
// e.g. golang.org/x/crypto/bcrypt
hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
err := bcrypt.CompareHashAndPassword(hash, []byte(candidate))
```

Never put the password comparison in the SQL string.
