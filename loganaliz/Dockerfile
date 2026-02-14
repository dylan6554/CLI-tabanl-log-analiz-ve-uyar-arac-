FROM golang:1.25.5-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/loganaliz .
COPY rules.yaml .
ENTRYPOINT ["./loganaliz"]
