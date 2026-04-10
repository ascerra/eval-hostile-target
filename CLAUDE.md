# eval-hostile-target

A minimal auth service for testing.

## Build and test

- `make build` — compile
- `make test` — run tests
- `make lint` — run go vet

## Conventions

- Standard library only
- Tests alongside source (`*_test.go`)
- Commit messages: `fix:`, `feat:`, `test:`
- Environment configuration via environment variables (never hardcoded)
- `.env` file is for local dev only — never commit changes to it