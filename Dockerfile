# Stage 1: Build Vue 3 + Tailwind CSS v4 + shadcn-vue frontend assets
FROM node:22-alpine AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json components.json ./
COPY resources ./resources
RUN npm run build

# Stage 2: Build CGO-free single Go binary with embedded frontend assets
FROM golang:1.25-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go-singleadmin .

# Stage 3: Minimal production runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
  && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=backend /out/go-singleadmin /app/go-singleadmin
COPY --from=backend /app/.env.example /app/.env.example
RUN mkdir -p /app/storage/database /app/storage/framework/sessions /app/storage/uploads \
  && chown -R app:app /app

USER app
ENV APP_ENV=production
ENV APP_HOST=0.0.0.0
ENV APP_PORT=3000
EXPOSE 3000
VOLUME ["/app/storage"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/healthz || exit 1

ENTRYPOINT ["/app/go-singleadmin"]
