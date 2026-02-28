FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o resource-server cmd/server/main.go


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/resource-server .
COPY certs ./certs
COPY keys ./keys

CMD ["./resource-server"]