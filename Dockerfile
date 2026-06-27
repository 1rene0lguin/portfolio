# --- STAGE 1: Builder ---
FROM golang:alpine AS builder

# Instalar certificados CA y herramientas básicas
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Primero copiamos dependencias para aprovechar el caché de Docker
COPY go.mod ./
RUN go mod download

# Copiamos el código fuente
COPY . .

# Compilamos el binario estático (CGO_ENABLED=0 es vital para Alpine)
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o portfolio-web ./cmd/server

# --- STAGE 2: Runner ---
FROM alpine:latest

# Certificados de seguridad (buena práctica aunque este servicio no llame APIs externas)
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Copiamos el binario del stage anterior
COPY --from=builder /app/portfolio-web .

# Copiamos los archivos estáticos del portafolio (VITAL: Docker no copia carpetas solas)
COPY --from=builder /app/web ./web

# Puerto que expone el contenedor (Railway inyecta PORT en runtime)
EXPOSE 8080

# Comando de arranque
CMD ["./portfolio-web"]
