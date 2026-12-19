FROM golang:1.27-alpine AS build
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/rigit-api ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata su-exec \
    && mkdir -p /data/files \
    && chown -R nobody:nobody /data
WORKDIR /app
COPY --from=build /out/rigit-api /app/rigit-api
COPY migrations /app/migrations
COPY entrypoint.sh /app/entrypoint.sh
RUN chmod +x /app/entrypoint.sh
ENV MIGRATIONS_PATH=/app/migrations
ENV HTTP_ADDR=:8080
ENV STORAGE_PATH=/data/files
EXPOSE 8080
ENTRYPOINT ["/app/entrypoint.sh"]
