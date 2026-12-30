# Development stage
FROM golang:1.25-alpine AS dev

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod ./

RUN go mod download

COPY . .

EXPOSE 8080

CMD ["go", "run", "./cmd/api"]


# Production build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath \
    -o /out/api ./cmd/api


# Production runtime stage
FROM alpine:3.22 AS production

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/api ./api

EXPOSE 8080

CMD ["./api"]
