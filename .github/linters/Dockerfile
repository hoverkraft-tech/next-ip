FROM ghcr.io/hoverkraft-tech/docker-base-images/super-linter:2.1.0@sha256:b808b89acf33518813e8efd088cde5f3d9ddf62bbccd14d6bd0124380361d33c

ARG UID=1000
ARG GID=1000
USER ${UID}:${GID}
HEALTHCHECK --interval=5m --timeout=10s --start-period=30s --retries=3 CMD ["/bin/sh", "-c", "test -d /github/home"]

# Lint every Go package with GO_MODULES; standalone-file mode cannot span packages.
# Use the Go compiler bundled with golangci-lint to keep export-data formats compatible.
ENV VALIDATE_GO=false \
    GOTOOLCHAIN=local \
    LOG_LEVEL=INFO \
    IGNORE_GITIGNORED_FILES=true
