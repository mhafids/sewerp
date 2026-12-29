#!/bin/sh
# Local push gate for the Go backend. Mirrors the cheap half of
# .github/workflows/ci-test-gate.yml: gofmt, vet and tests. Race detection,
# gosec and govulncheck stay in CI.
set -eu

test_db_reachable() {
  command -v pg_isready >/dev/null 2>&1 || return 1
  if [ -n "${TEST_DATABASE_URL:-}" ]; then
    pg_isready -q -d "$TEST_DATABASE_URL"
  else
    pg_isready -q -h 127.0.0.1 -p 5433
  fi
}

echo "==> gofmt"
unformatted="$(gofmt -l cmd internal tests)"
if [ -n "$unformatted" ]; then
  echo "Unformatted Go files:" >&2
  echo "$unformatted" >&2
  exit 1
fi

echo "==> go vet"
go vet ./...

if [ "${REQUIRE_DB_TESTS:-0}" = "1" ] || test_db_reachable; then
  echo "==> go test"
  go test ./...
else
  echo "Skipping Go tests: no test database reachable."
  echo "Set TEST_DATABASE_URL to run them, for example:"
  echo "  TEST_DATABASE_URL=postgres://user:pass@127.0.0.1:5432/sewerp_test git push"
fi
