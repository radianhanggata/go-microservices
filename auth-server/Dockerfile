FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o auth-server cmd/server/main.go


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/auth-server .
COPY .env .
COPY certs ./certs
COPY keys ./keys

EXPOSE 8443

CMD ["./auth-server"]