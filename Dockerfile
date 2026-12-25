############################
# STEP 1 build executable binary
############################
FROM golang:1.27.5-alpine3.25 AS builder
RUN --mount=type=cache,id=gowa-apk-1,target=/var/cache/apk,sharing=locked \
    for attempt in 1 2 3 4 5; do \
        apk add --timeout 120 --cache-dir /var/cache/apk --cache-packages --cache-predownload --update-cache gcc musl-dev gcompat && break; \
        if [ "$attempt" -eq 5 ]; then exit 1; fi; \
        sleep 5; \
    done
WORKDIR /whatsapp

# Cache dependencies — only re-downloads when go.mod/go.sum change
COPY ./src/go.mod ./src/go.sum ./
RUN for attempt in 1 2 3; do \
        go mod download && break; \
        if [ "$attempt" -eq 3 ]; then exit 1; fi; \
        sleep 5; \
    done

# Copy source and build
COPY ./src .
# Keep package progress visible so remote builders do not cancel a long,
# otherwise silent compilation as an idle command.
RUN go build -v -ldflags="-w -s" -o /app/whatsapp

############################
## STEP 2 build a smaller image
############################
FROM alpine:3.25.0
RUN --mount=type=cache,id=gowa-apk-2,target=/var/cache/apk,sharing=locked \
    for attempt in 1 2 3 4 5; do \
        apk add --timeout 120 --cache-dir /var/cache/apk --cache-packages --cache-predownload --update-cache ffmpeg libwebp-tools poppler-utils tzdata su-exec && break; \
        if [ "$attempt" -eq 5 ]; then exit 1; fi; \
        sleep 5; \
    done

# BusyBox adduser rejects uid == gid when that gid already exists as a group; use distinct ids.
# Host bind mounts (if entrypoint cannot chown): chown -R 20001:20000 storages statics
ARG APP_UID=20001
ARG APP_GID=20000
RUN addgroup -g "${APP_GID}" gowa && \
	adduser -D -u "${APP_UID}" -G gowa -h /app gowauser

ENV TZ=UTC \
	APP_PORT=3001
WORKDIR /app

# Copy compiled from builder.
COPY --from=builder /app/whatsapp /app/whatsapp
COPY docker/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh && chown -R gowauser:gowa /app

# Root only for entrypoint (ownership fix on volumes); process becomes gowauser.
USER root
EXPOSE 3001
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
	CMD wget -qO- "http://127.0.0.1:${APP_PORT:-3001}/health" >/dev/null || exit 1
ENTRYPOINT ["/entrypoint.sh"]
CMD [ "rest" ]
