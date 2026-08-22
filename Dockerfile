FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -trimpath -ldflags='-s -w' -o /out/gzheritage ./cmd/server

FROM debian:bookworm-slim
RUN useradd --system --create-home heritage && mkdir -p /var/lib/gzheritage && chown -R heritage:heritage /var/lib/gzheritage
COPY --from=build /out/gzheritage /app/gzheritage
COPY migrations /app/migrations
USER heritage
WORKDIR /app
ENV GZHERITAGE_ADDR=:8080 GZHERITAGE_DB=/var/lib/gzheritage/gzheritage.db GZHERITAGE_WORKER_INTERVAL=2s
EXPOSE 8080
ENTRYPOINT ["/app/gzheritage"]
