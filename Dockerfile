# Stage 1: build the program
# Changed: now uses Go 1.27 to match what go.mod requires
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o opay_clone ./cmd/server

# Stage 2: the small image that actually runs
FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/opay_clone .
COPY --from=builder /app/web ./web
COPY --from=builder /app/docs ./docs

EXPOSE 8080

CMD ["./opay_clone"]