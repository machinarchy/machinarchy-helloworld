# syntax=docker/dockerfile:1
#
# Base images are pinned by digest (multi-arch index); the tag is in the
# comment above each FROM. Dependabot (docker ecosystem) proposes updates.

# golang:1.27.4-bookworm
FROM --platform=$BUILDPLATFORM golang@sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34 AS build

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
      -o /out/machinarchy-helloworld ./cmd/machinarchy-helloworld

# gcr.io/distroless/static-debian12:nonroot
FROM gcr.io/distroless/static-debian12@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/machinarchy-helloworld /machinarchy-helloworld
EXPOSE 8080
USER nonroot:nonroot
STOPSIGNAL SIGTERM
ENTRYPOINT ["/machinarchy-helloworld"]
