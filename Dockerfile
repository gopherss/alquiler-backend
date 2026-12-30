FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/api ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/api /app/api
COPY migrations /app/migrations
COPY docs /app/docs
ENV PORT=1323 \
    APP_ENV=production \
    MIGRATIONS_PATH=file://migrations
EXPOSE 1323
CMD ["/app/api"]
