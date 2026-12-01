FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata gettext

WORKDIR /app
COPY artifacts/backend/server /app/server
COPY backend/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/server /app/docker-entrypoint.sh && mkdir -p /app/logs

EXPOSE 8080

ENTRYPOINT ["/app/docker-entrypoint.sh"]
