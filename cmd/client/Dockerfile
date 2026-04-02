# STAGE 1: Build the binary
FROM golang:1.26-alpine AS builder

RUN go install github.com/go-delve/delve/cmd/dlv@latest

ENV CGO_ENABLED=0
# Set the working directory inside the container
WORKDIR /app

# Copy dependency files first (better for caching)
COPY go.mod ./
COPY go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY ./cmd/client/ ./cmd/client/

# Build the specific server binary
# Replace 'cmd/server/main.go' with the actual path to your server main
RUN CGO_ENABLED=0 GOOS=linux go build -o /client ./cmd/client/client.go

# STAGE 2: Run the binary
FROM alpine:latest

RUN apk add tcpdump nmap-ncat

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /go/bin/dlv /
COPY --from=builder /client /

# Run the server
CMD ["/client"]