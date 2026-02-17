# Multi-stage Dockerfile
# 1) Build a static linux binary for the project
# 2) Copy the binary into the official ejabberd image so it can be used
#    as an external auth program (pipe-based external auth executable).

### Builder stage
FROM golang:1.25-alpine AS builder

# Install git (if needed to fetch modules) and ca-certificates for TLS
RUN apk add --no-cache git ca-certificates

WORKDIR /src

# Copy module files first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the sources
COPY . .

# Build a static, stripped binary suitable for a minimal runtime image
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o oauth-login-ejabberd


### Final stage: use the official ejabberd image and install the binary
FROM ejabberd/ecs:26.02

# Run as root to copy files in and set permissions
USER root

# Copy the built binary from the builder stage
COPY --from=builder /src/oauth-login-ejabberd /opt/ejabberd/bin/oauth-login-ejabberd
RUN chmod +x /opt/ejabberd/bin/oauth-login-ejabberd

# Optional: copy a default oauth config file into the ejabberd config directory
# If you provide oauth-login-ejabberd.yaml next to the Dockerfile it will be copied in.
#COPY oauth-login-ejabberd.yaml /opt/ejabberd/conf/oauth-login-ejabberd.yaml
#RUN chown ejabberd:ejabberd /opt/ejabberd/conf/oauth-login-ejabberd.yaml || true

# Use the ejabberd image's default user when starting
USER ejabberd

# The ejabberd base image defines its own ENTRYPOINT/CMD; we don't override it.
# The external auth binary will be installed at /opt/ejabberd/bin/oauth-login-ejabberd

# Helpful metadata
LABEL org.opencontainers.image.source="https://example.com/your-repo/oauth-login-ejabberd"

# Expose ports that ejabberd commonly uses (kept consistent with the base image)
EXPOSE 5222 5269 5280

