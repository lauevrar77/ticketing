#!/usr/bin/env bash
#
# Offline brute-force of an unsalted SHA-256 password hash.
#
# The hash is the value stored in the `operators.password_hash` column.
# The wordlist defaults to ./wordlist.txt (committed next to this script).
#
# Usage:
#   ./bruteforce.sh <sha256-hex> [wordlist]
#
# Examples:
#   ./bruteforce.sh 5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8
#   ./bruteforce.sh c0fa141c657cce66ec88a9a6d56dab84feae35c2301dfed4b240528df8b8d6e1 my-list.txt
#
set -euo pipefail

if [[ $# -lt 1 ]]; then
  printf 'Usage: %s <sha256-hex> [wordlist]\n' "$(basename "$0")" >&2
  exit 2
fi

target="${1,,}"                                    # normalise to lowercase
wordlist="${2:-$(dirname "$0")/wordlist.txt}"

if [[ ! -r "$wordlist" ]]; then
  printf 'Wordlist not found or unreadable: %s\n' "$wordlist" >&2
  exit 2
fi

count=0
while IFS= read -r candidate || [[ -n "$candidate" ]]; do
  count=$((count + 1))
  computed="$(printf '%s' "$candidate" | sha256sum | awk '{print $1}')"
  if [[ "$computed" == "$target" ]]; then
    printf 'Found after %d attempt(s): %s\n' "$count" "$candidate"
    exit 0
  fi
done < "$wordlist"

printf 'No match in %s (%d candidate(s))\n' "$wordlist" "$count" >&2
exit 1
