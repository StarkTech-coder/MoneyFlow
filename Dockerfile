# 1. Aşama: Derleme (Builder) - Sürümü güncelledik
FROM golang:1.26-alpine AS builder

# Bağımlılıkları kur
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# Kaynak kodları kopyala ve derle
COPY . .
# main.go dosyanın nerede olduğunu kontrol et, muhtemelen cmd/main.go veya main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o moneyflow ./cmd/main.go

# 2. Aşama: Çalıştırma (Final)
FROM alpine:latest

# Güvenlik için
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Sadece derlenmiş binary dosyasını kopyala
COPY --from=builder /app/moneyflow .
# Eğer .env dosyan varsa onu da kopyala
#COPY --from=builder /app/.env .

# Portu aç ve çalıştır
EXPOSE 8080
CMD ["./moneyflow"]