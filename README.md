# Machinarchy Hello World

A tiny Go web application with a Machinarchy-inspired industrial interface. It is intentionally just a Hello World website: no command execution, no database, no frontend framework, and no third-party Go dependencies.

## Run locally

Requires Go 1.27 or newer.

```bash
go run ./cmd/machinarchy-helloworld
```

Open <http://localhost:8080>.

The server listens on `:8080` by default. Set `HTTP_ADDR` or pass `-addr` to change it:

```bash
HTTP_ADDR=127.0.0.1:9090 go run ./cmd/machinarchy-helloworld
# or
go run ./cmd/machinarchy-helloworld -addr 127.0.0.1:9090
```

## Endpoints

| Method | Path | Description |
|---|---|---|
| `GET` | `/` | Machinarchy Hello World page |
| `GET` | `/assets/styles.css` | Embedded stylesheet |
| `GET` | `/healthz` | JSON health check |

## Development

```bash
make help    # list targets
make run
make check   # fmt, tidy, vet, race tests, lint, build
```

The HTML and CSS are embedded into the Go binary, so the application can run without a separate assets directory at deployment time.

## Docker

```bash
docker build -t machinarchy-helloworld .
docker run --rm -p 8080:8080 machinarchy-helloworld
```

## Visual direction

The UI follows the supplied Machinarchy identity: machine black, burnt steel, oxide rust, industrial orange and aged ivory; restrained industrial markings; technical typography; subtle CRT/blueprint texture; and a clean, readable product interface. It uses no remote fonts, images or JavaScript.
