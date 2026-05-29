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
COPY ./cmd/server/ ./cmd/server/

# Build the specific server binary
# Replace 'cmd/server/main.go' with the actual path to your server main
#RUN CGO_ENABLED=0 go build -gcflags "all=-N -l" -o /server ./cmd/server/server.go
RUN CGO_ENABLED=0 go build -o /server ./cmd/server/server.go

# STAGE 2: Run the binary
FROM alpine:latest

RUN apk add tcpdump nmap-ncat

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /go/bin/dlv /
COPY --from=builder /server /server

# Run the server
CMD ["/server"]
