---
name: Go Dockerfile Best Practices
description: Instructions for creating production-ready Dockerfiles for Go applications using multi-stage builds and distroless images.
---

# Go Dockerfile Best Practices

Follow these guidelines when containerizing Go applications to ensure small, secure, and efficient images.

## 1. Use Multi-Stage Builds
Always separate the build environment from the runtime environment.
- **Build Stage**: Use a full Go image (e.g., `golang:1.24-alpine`) to compile the code.
- **Runtime Stage**: Use a minimal image (e.g., `gcr.io/distroless/static`) to run the binary.

## 2. Match Go Versions
Ensure the Go version in the Dockerfile matches the version specified in `go.mod`.
- Check `go.mod`: `go 1.25.5` -> Use `golang:1.25-alpine`
- **Why**: Mismatches can cause build failures due to toolchain requirements.

## 3. Build Static Binaries
Disable CGO to ensure the binary relies on no external shared libraries, which is required for `distroless/static`.
- Command: `CGO_ENABLED=0 GOOS=linux go build -o app .`

## 4. Security Best Practices
- **Non-Root User**: Run the application as a non-root user. Distroless images often provide a user (e.g., `65532`).
- **Minimal Base**: Distroless images contain only the application and its runtime dependencies, reducing the attack surface.

## Example Dockerfile

```dockerfile
# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Optimize caching by downloading dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Build the application
COPY . .
# -ldflags="-w -s" reduces binary size by stripping debug information
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o myapp .

# Runtime Stage
FROM gcr.io/distroless/static:nonroot

WORKDIR /

# Copy binary from builder
COPY --from=builder /app/myapp .

# Run as non-root (provided by distroless)
USER 65532:65532

ENTRYPOINT ["/myapp"]
```
