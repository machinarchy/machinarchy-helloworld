# Repository instructions

## Project boundary

A minimal Hello World web application with a Machinarchy-inspired interface.
Go standard library only; no command execution, database, frontend framework,
JavaScript, remote fonts or third-party dependencies. Adding any of these needs
an explicit product decision.

## Package layout

| Package | Responsibility |
|---|---|
| `cmd/machinarchy-helloworld` | Composition root only |
| `internal/web` | HTTP handler, security headers, embedded assets |

Do not create a catch-all package.

## Engineering requirements

- Keep the server bounded: timeouts on `http.Server`, graceful shutdown.
- Keep the Content-Security-Policy strict; no inline scripts or styles.
- Docker image stays non-root.
- Never commit secrets.

## Required checks

```bash
make check
```
