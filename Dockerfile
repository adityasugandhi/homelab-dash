# Stage 1: Build the Go binary
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o homelab-dash .

# Stage 2: Minimal runtime image
FROM alpine:3.21

COPY --from=builder /app/homelab-dash /usr/local/bin/homelab-dash

EXPOSE 9090
ENTRYPOINT ["homelab-dash"]
