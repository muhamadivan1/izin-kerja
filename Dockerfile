# Tahap 1: build frontend React.
FROM node:22-alpine AS fe
WORKDIR /fe
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Tahap 2: build backend Go.
FROM golang:1.24-alpine AS go
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/izin ./cmd/izin

# Tahap 3: image akhir kecil berisi binary + hasil build frontend.
FROM alpine:3.20
RUN adduser -D -u 10001 app && mkdir -p /data && chown app /data
USER app
WORKDIR /app
COPY --from=go /out/izin /app/izin
COPY --from=fe /fe/dist /app/frontend/dist
ENV PORT=8080 DATA_FILE=/data/izin.json FRONTEND_DIR=/app/frontend/dist
EXPOSE 8080
CMD ["/app/izin"]
