# syntax=docker/dockerfile:1

FROM golang:1.26-bookworm AS build

ARG SERVICE
ARG VERSION=development

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
      -trimpath \
      -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/service ./cmd/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/service /usr/local/bin/service

USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/service"]
