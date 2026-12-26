# syntax=docker/dockerfile:1
#
# Base images are pinned by digest (multi-arch index); the tag is in the
# comment above each FROM. Dependabot (docker ecosystem) proposes updates.

# golang:1.27.5-bookworm
FROM --platform=$BUILDPLATFORM golang@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build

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
FROM gcr.io/distroless/static-debian12@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/machinarchy-helloworld /machinarchy-helloworld
EXPOSE 8080
USER nonroot:nonroot
STOPSIGNAL SIGTERM
ENTRYPOINT ["/machinarchy-helloworld"]
