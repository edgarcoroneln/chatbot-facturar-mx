FROM golang:1.24-alpine AS builder

WORKDIR /app

# Dependencias de sistema para compilación y Playwright
RUN apk add --no-cache \
    gcc \
    musl-dev \
    git \
    curl \
    ca-certificates \
    tzdata \
    chromium \
    nss \
    freetype \
    fontconfig \
    ttf-freefont

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Compilar binario estático
RUN CGO_ENABLED=1 GOOS=linux go build -o asistente-facturacion ./cmd/internal

FROM alpine:3.19

WORKDIR /app

# Runtime de Chromium para Playwright headless y Tesseract (OCR de tickets en español)
RUN apk add --no-cache \
    tesseract-ocr \
    tesseract-ocr-data-spa \
    chromium \
    nss \
    freetype \
    fontconfig \
    ttf-freefont \
    ca-certificates \
    tzdata

COPY --from=builder /app/asistente-facturacion ./asistente-facturacion

# Volumen para persistir SQLite
VOLUME ["/app/data"]

ENV GIN_MODE=release
ENV TZ=America/Mexico_City

EXPOSE 8080

ENTRYPOINT ["./asistente-facturacion"]
