FROM golang:1.22.5-alpine AS builder
WORKDIR /app

RUN apk add --no-cache \
	gcc \
	musl-dev \
	ca-certificates

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server  -ldflags '-s -w -extldflags "-static"' ./cmd/web

FROM scratch
WORKDIR /app


COPY --from=builder /app/server ./
COPY --from=builder /app/templates ./templates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080

CMD ["/app/server"]
