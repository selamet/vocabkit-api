# Stage 1: build
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o vocabkit-api ./cmd/api

# Stage 2: final
FROM alpine:3.19

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/vocabkit-api .
COPY --from=builder /app/migrations ./migrations

USER appuser

EXPOSE 8080

CMD ["./vocabkit-api"]
