# ============================================================
# Build stage
# ============================================================

FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy Go module files first.
# This allows Docker to cache dependencies.
COPY go.mod ./

RUN go mod download

# Copy application source.
COPY . .

# Build the application.
RUN go build -o home-control .


# ============================================================
# Runtime stage
# ============================================================

FROM alpine:latest

WORKDIR /app

# Copy compiled Go binary.
COPY --from=builder /app/home-control .

# Copy frontend.
COPY --from=builder /app/static ./static
COPY --from=builder /app/templates ./templates

# Create data directory.
RUN mkdir -p /app/data

EXPOSE 8080

CMD ["./home-control"]