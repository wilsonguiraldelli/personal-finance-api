# Estágio 1: compila um binário estático
FROM golang:1.26-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /api .

# Estágio 2: só o binário, certificados (HTTPS da Pluggy) e fuso horário
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
USER app
COPY --from=build /api /api
EXPOSE 8080
CMD ["/api"]
