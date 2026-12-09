# syntax=docker/dockerfile:1
#
# Suggested improvement: pin both bases by digest like machinarchy-agent
# (tag in a comment above each FROM) and let Dependabot propose updates.
FROM --platform=$BUILDPLATFORM golang:1.27.4-bookworm AS build

ARG TARGETOS=linux
ARG TARGETARCH=amd64

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -buildvcs=false -ldflags="-s -w" \
      -o /out/machinarchy-helloworld ./cmd/machinarchy-helloworld

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/machinarchy-helloworld /machinarchy-helloworld
EXPOSE 8080
USER nonroot:nonroot
STOPSIGNAL SIGTERM
ENTRYPOINT ["/machinarchy-helloworld"]
