FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o blockchain-intel ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/blockchain-intel .
COPY --from=builder /app/web ./web
COPY --from=builder /app/data ./data

EXPOSE 8080
CMD ["./blockchain-intel"]