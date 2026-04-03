FROM golang:1.25-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
RUN CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=${VERSION}" -o /ratesd ./cmd/ratesd

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /ratesd /usr/local/bin/ratesd
COPY --from=builder /app/migrations/ /app/migrations/

WORKDIR /app

EXPOSE 50051 9090

ENTRYPOINT ["ratesd"]
