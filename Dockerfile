# syntax=docker/dockerfile:1

# ------------------------------------------------------------------------------
# Build stage
# ------------------------------------------------------------------------------
FROM golang:1.22-alpine AS build

WORKDIR /src

# Cache module downloads separately from source changes.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w" \
      -o /out/nitrade-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
      -ldflags="-s -w" \
      -o /out/nitrade-migrate ./cmd/migrate

# ------------------------------------------------------------------------------
# Runtime stage — distroless: no shell, no package manager, non-root.
# ------------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=build /out/nitrade-api     /app/nitrade-api
COPY --from=build /out/nitrade-migrate /app/nitrade-migrate
# Trusted root CAs for outbound TLS (optional but harmless when unused).
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

USER nonroot:nonroot

EXPOSE 8080

# Override at runtime for the migration container: docker run --entrypoint /app/nitrade-migrate ...
ENTRYPOINT ["/app/nitrade-api"]
