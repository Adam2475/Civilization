# Stadio 1: Compilazione del binario e dei sorgenti
FROM golang:1.26 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN apk add --no-cache curl
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server main.go

# Stadio 2: Esecuzione minimale runtime
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server .

# Copia dei template HTML, del compilato del client e delle risorse grafiche 3D statiche
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/web/dist ./web/dist
COPY --from=builder /app/web/public/assets ./web/public/assets

EXPOSE 8080
CMD ["./server"]