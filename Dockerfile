FROM golang:1.23-bookworm AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /bin/lap-api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /bin/lap-migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /bin/lap-seed ./cmd/seed
FROM debian:bookworm-slim
RUN useradd -r -u 10001 app && mkdir -p /app/storage/app/public && chown -R app:app /app
WORKDIR /app
COPY --from=builder /bin/lap-* /usr/local/bin/
COPY migrations ./migrations
USER app
EXPOSE 8080
CMD ["lap-api"]
