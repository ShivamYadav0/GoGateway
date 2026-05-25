FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG SERVICE=api

# Limit memory usage
RUN CGO_ENABLED=0 GOOS=linux GOMAXPROCS=1 go build -o /main ./cmd/${SERVICE}

# ---- Runtime ----
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /main .

CMD ["./main"]