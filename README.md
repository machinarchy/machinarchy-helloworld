# Machinarchy Hello World

<picture>
  <source srcset="docs/page-light.png" media="(prefers-color-scheme: light)">
  <img src="docs/page-dark.png" width="1280" alt="The page: Rivet the robot waves and says &quot;Hello from edge-kyiv-01&quot;. Below it are the version, how long the app runs, the system and the health check.">
</picture>

A small web app to test [Machinarchy](https://github.com/machinarchy/machinarchy) with. Put it on a host and open the page: it says which host answered and which version runs there.

It is one Go program with the page inside. It uses the standard library only, has no database and no JavaScript, and never runs a command.

## What the page tells you

| On the page | What you learn in a test |
|---|---|
| **Hello from** and the host name | Which host answered. Behind a load balancer, press **Say hello again**: another host may answer. |
| **Version** | Whether the new version arrived. |
| **Running for** | Whether the app was restarted, and when. |
| **System** | Whether the right program is on the host, for example `linux/amd64` or `linux/arm64`. |
| **Health check** | The address to check from outside: `GET /healthz`. |

Everyone who can open the page sees the host name and the version. Don't put it on the open internet if those are private.

## Run it

Requires Go 1.27 or newer.

```bash
make run
```

Open <http://localhost:8080>.

The app listens on `:8080`. Set `HTTP_ADDR` or pass `-addr` to change it:

```bash
HTTP_ADDR=127.0.0.1:9090 make run
# or
go run ./cmd/machinarchy-helloworld -addr 127.0.0.1:9090
```

## Build it for a host

`make build` writes one file, `bin/machinarchy-helloworld`. Copy it to the host and start it; it needs nothing else.

```bash
GOOS=linux GOARCH=amd64 make build                  # for a Linux host, from any computer
GOOS=linux GOARCH=amd64 make build VERSION=v0.2.0   # with a version of your choice
```

Without `VERSION`, the version comes from Git. Build it twice with two versions to watch a change arrive on the page.

With Docker:

```bash
make docker-build VERSION=v0.2.0
docker run --rm -p 8080:8080 machinarchy-helloworld:v0.2.0
```

## Addresses

| Method | Path | What it returns |
|---|---|---|
| `GET` | `/` | The page |
| `GET` | `/healthz` | `{"service":"machinarchy-helloworld","status":"ok"}` |
| `GET` | `/assets/…` | The stylesheet, the icon and the fonts of the page |

## Development

```bash
make help    # list targets
make check   # fmt, tidy, vet, race tests, lint, build
```

The page is `internal/web/assets/index.html` and `styles.css`. Both are inside the program, so build it again after a change.

## The look

Colours, fonts and Rivet the robot are Machinarchy's, from [`docs/brand`](https://github.com/machinarchy/machinarchy/tree/main/docs/brand) in the main repository. The page is dark or light, like your system. It loads nothing from other servers: the fonts are inside the program, under the [SIL Open Font License](internal/web/assets/fonts/LICENSE.txt).
