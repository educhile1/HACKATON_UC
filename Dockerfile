# syntax=docker/dockerfile:1

# ==============================================================================
# Stage 1: Build static API binary (Go 1.27.5, Debian 13 Trixie, CGO disabled)
# ==============================================================================
FROM golang:1.27.5-trixie AS builder-api
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/api \
    ./cmd/api

# ==============================================================================
# Stage 2: Build isolated goose migrator binary (separate module)
# ==============================================================================
FROM golang:1.27.5-trixie AS builder-migrator
WORKDIR /src/tools/migrator

COPY tools/migrator/go.mod tools/migrator/go.sum ./
RUN go mod download && go mod verify

COPY tools/migrator/main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/migrator \
    .

# ==============================================================================
# Target: Production API Runtime (Distroless Debian 13, nonroot UID 65532)
# ==============================================================================
FROM gcr.io/distroless/static-debian13:nonroot AS api
COPY --from=builder-api /out/api /api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/api"]

# ==============================================================================
# Target: Isolated Migration Runner Job (Distroless Debian 13, nonroot UID 65532)
# ==============================================================================
FROM gcr.io/distroless/static-debian13:nonroot AS migrator
COPY --from=builder-migrator /out/migrator /migrator
COPY db/migrations /migrations
USER 65532:65532
ENTRYPOINT ["/migrator"]
