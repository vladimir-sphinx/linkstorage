FROM golang:1.26
LABEL authors="sphinx"

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY .. .

# Build the application
RUN go build -o /app/linkstorage ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/link-storage .

EXPOSE 8080

CMD ["./link-storage"]