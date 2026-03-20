# syntax=docker/dockerfile:1.7

# =============================================================================
# Multi-stage Docker Build
# =============================================================================
#
# Stage 1 (build): Go toolchain (~1 GB) compiles the application into a static binary.
# Stage 2 (final): Scratch image (~10 MB) contains ONLY the binary.
#
# Why multi-stage?
#   - The final image contains no Go toolchain, shell, or package manager.
#   - Minimal attack surface — nothing to exploit if the container is compromised.
#   - Fast to pull and deploy (10 MB vs 1 GB).
# =============================================================================

ARG GO_VERSION=1.25
ARG TARGETOS
ARG TARGETARCH

# ============================
# Stage 1: Build
# ============================

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build

# ca-certificates: required for HTTPS requests (if the app calls external APIs).
# tzdata: timezone database for time.LoadLocation() — without it,
# timezone operations will fail in the scratch image (which has no OS packages).
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /src

# Copy dependency files first — Docker caches this layer.
# Subsequent builds will skip `go mod download` if go.mod/go.sum haven't changed.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0: build a fully static binary with no C dependencies.
#   Required for scratch — scratch has no libc.
# -trimpath: removes local file paths from the binary (reproducible builds).
# -ldflags="-s -w": strips debug symbols and DWARF information — reduces binary
#   size by ~30% with no impact on runtime behavior.
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /bin/app ./cmd/service

# ============================
# Stage 2: Final (scratch)
# ============================

# Scratch = empty image. No shell, no ls, no cat, no package manager.
# This image contains ONLY what we explicitly COPY into it.
FROM --platform=$BUILDPLATFORM scratch AS final

WORKDIR /

# Copy CA certificates so the application can make HTTPS requests.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Copy timezone data so that time.LoadLocation("Europe/Moscow") works.
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
# The compiled Go binary — the entire application.
COPY --from=build /bin/app /app

# Run as a non-root user for security. UID 10001 doesn't exist in the image
# (scratch has no /etc/passwd), but the kernel only cares about the numeric ID.
USER 10001:10001

CMD ["/app"]
