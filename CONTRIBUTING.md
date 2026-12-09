# Contributing

1. Read `AGENTS.md`.
2. Keep changes small and add or update tests for behavior changes.
3. Run `make check` before opening a pull request.

## Go conventions

- Prefer small functions and explicit dependencies.
- Return errors with context.
- Use structured `log/slog` fields.
- Do not use package-global mutable runtime state.
