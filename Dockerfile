# Stage 1: Build
FROM golang:1.18-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o myapp ./cmd/api/main.go

# Stage 2: Run (tiny image, no Go toolchain)
FROM alpine

WORKDIR /app

COPY --from=builder /app/myapp .
COPY --from=builder /app/database/migrations ./database/migrations

ENTRYPOINT ["./myapp"]
