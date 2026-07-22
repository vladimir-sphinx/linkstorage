FROM golang:1.26 AS builder

WORKDIR /build

COPY cmd /build/cmd
COPY config /build/config
COPY internal /build/internal

# Copy go mod files
COPY go.mod go.sum /build/

RUN go mod download && \
  CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
#  -ldflags="-w -s -extldflags '-static'" \
  -o /cmd/linkstorage ./cmd/main.go && \
  chmod +x /cmd/linkstorage

FROM alpine:latest
#RUN apk --no-cache add ca-certificates

WORKDIR /app

ENV DB_HOST=postgres
ENV DB_PORT=5432
ENV DB_USER=postgres
ENV DB_PASSWORD=postgres
ENV DB_NAME=postgres
ENV REDIS_HOST=redis
ENV REDIS_PORT=6379
ENV REDIS_PASSWORD=
ENV REDIS_DB=0
ENV REDIS_TTL=1m

COPY --from=builder /cmd/linkstorage .

EXPOSE 8080
#CMD ["/cmd/linkstorage"]
CMD ["./linkstorage"]