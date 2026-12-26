# syntax=docker/dockerfile:1
#
# Base images are pinned by digest (multi-arch index); the tag is in the
# comment above each FROM. Dependabot (docker ecosystem) proposes updates.

# golang:1.27.5-bookworm
FROM --platform=$BUILDPLATFORM golang@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=dev

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=${VERSION}" \
      -o /out/machinarchy-helloworld ./cmd/machinarchy-helloworld

# gcr.io/distroless/static-debian12:nonroot
FROM gcr.io/distroless/static-debian12@sha256:d75cdd72874d4790092fcb1b058493ecf6bb5bf2b2b897045b00ff01d91843f2
COPY --from=build /out/machinarchy-helloworld /machinarchy-helloworld
EXPOSE 8080
USER nonroot:nonroot
STOPSIGNAL SIGTERM
ENTRYPOINT ["/machinarchy-helloworld"]
