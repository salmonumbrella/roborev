FROM --platform=$BUILDPLATFORM oven/bun:1.4.4 AS bun

# The web bundle is platform-independent, so build it once on the builder.
FROM --platform=$BUILDPLATFORM node:26.12.1-bookworm AS web
COPY --from=bun /usr/local/bin/bun /usr/local/bin/bun

WORKDIR /src
COPY package.json bun.lock ./
COPY web/package.json web/
COPY packages/roborev-ui/package.json packages/roborev-ui/
# @kenn-io/kit-ui is a commit-pinned public git dependency; git ships in the
# node:bookworm image.
RUN bun install --frozen-lockfile

COPY . .
RUN cd web && bun run build && bun run assets:check

FROM --platform=$BUILDPLATFORM golang:1.27.4-bookworm AS build

# "|" falls back to the source repo on any proxy error, including HTTP/2 stream resets mid-download.
ENV GOPROXY="https://proxy.golang.org|direct"

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN rm -rf internal/web/dist
COPY --from=web /src/web/dist internal/web/dist

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
# The image owns the binary, so roborev update refuses to replace it. The image
# sets no telemetry ingest key, so it sends no telemetry.
ARG DISTRIBUTION=docker
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -buildvcs=false \
      -ldflags "-s -w -X go.kenn.io/roborev/internal/version.Version=${VERSION} -X go.kenn.io/roborev/internal/version.Distribution=${DISTRIBUTION} -X go.kenn.io/kit/telemetry/posthog.distribution=${DISTRIBUTION}" \
      -o /out/roborev ./cmd/roborev

FROM alpine:3.24.2

# The daemon runs git for every review.
RUN apk add --no-cache ca-certificates git \
    && addgroup -g 1000 roborev \
    && adduser -D -u 1000 -G roborev -h /data roborev \
    && mkdir -p /data \
    && chown 1000:1000 /data

COPY --from=build /out/roborev /usr/local/bin/roborev

ENV HOME=/data \
    ROBOREV_DATA_DIR=/data
WORKDIR /data
USER 1000:1000
ENTRYPOINT ["/usr/local/bin/roborev"]
CMD ["daemon", "run"]
