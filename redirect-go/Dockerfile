FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY redirect-go/ ./redirect-go/

RUN go build -o redirect ./redirect-go/cmd/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/redirect .

EXPOSE 8080

CMD ["./redirect"]
