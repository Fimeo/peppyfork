# Production image: the frontend assets, then the Go binary, in a small Alpine runtime.
# The same image serves the web (default command), runs the queue worker (queue:work),
# the scheduler (schedule:work) and the migrations (migrate --force).

FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:1.27-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# timetzdata embeds the time zones, so the boxes' local times need no tzdata package.
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN adduser -D -H -u 10001 app
COPY --from=binary /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
WORKDIR /app
COPY --from=binary /out/app /app/app
COPY --from=assets /src/public /app/public
RUN mkdir -p storage/app/public storage/app/private storage/framework storage/logs \
    && chown -R app:app storage
USER app
ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    TZ=Europe/Paris
EXPOSE 8000
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1
ENTRYPOINT ["/app/app"]
CMD ["serve"]
