# The web console (docs/console.md). Build from the repository root:
#   podman build -f images/console/Dockerfile -t swhurl-console .
# The console itself is v2's Go server (swhurl-v2 console); it reaches the API server directly, so the image carries
# no kubectl. Helm matches CI (.github/workflows/validate.yml) and SOPS is the tooling's. x86-64 only.
# The Go binary is static; the toolchain and Debian base match images/backup's.

FROM docker.io/library/golang:1.26.0-bookworm@sha256:2a0ba12e116687098780d3ce700f9ce3cb340783779646aafbabed748fa6677c AS v2
WORKDIR /src
COPY v2/go.mod v2/go.sum ./
RUN GOTOOLCHAIN=go1.26.0 GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org go mod download
COPY v2/ ./
RUN GOTOOLCHAIN=go1.26.0 GOPROXY=off GOSUMDB=off CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags='-s -w' -o /out/swhurl-v2 ./cmd/swhurl-v2

FROM docker.io/library/debian:bookworm-slim@sha256:7ff6ba31527b9e336162fa061746c366c4b2032f4d2cff2078bea43f78efe3f8 AS tools
ARG HELM_VERSION=v3.19.0
ARG HELM_SHA256=a7f81ce08007091b86d8bd696eb4d86b8d0f2e1b9f6c714be62f82f96a594496
ARG SOPS_VERSION=v3.12.1
ARG SOPS_SHA256=cf3136d20a6004405c986a48e179c3c7a731f777fbf105a37bd5dac5c9047100
RUN set -eux; \
    apt-get update; apt-get install -y --no-install-recommends curl ca-certificates; \
    mkdir /out; cd /tmp; \
    curl -fsSLo helm.tgz "https://get.helm.sh/helm-${HELM_VERSION}-linux-amd64.tar.gz"; \
    echo "${HELM_SHA256}  helm.tgz" | sha256sum -c -; tar -xzf helm.tgz linux-amd64/helm; install -m 0755 linux-amd64/helm /out/helm; \
    curl -fsSLo sops "https://github.com/getsops/sops/releases/download/${SOPS_VERSION}/sops-${SOPS_VERSION}.linux.amd64"; \
    echo "${SOPS_SHA256}  sops" | sha256sum -c -; install -m 0755 sops /out/sops

FROM docker.io/library/debian:bookworm-slim@sha256:7ff6ba31527b9e336162fa061746c366c4b2032f4d2cff2078bea43f78efe3f8
# Git reads the pinned public template sources; tokens and GitHub writes stay in the Go binary.
RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends ca-certificates git; \
    rm -rf /var/lib/apt/lists/*
COPY --from=tools /out/ /usr/local/bin/
COPY --from=v2 /out/swhurl-v2 /usr/local/bin/swhurl-v2
ENV HOME=/tmp \
    XDG_CACHE_HOME=/tmp/cache
WORKDIR /app
USER 65532:65532
EXPOSE 8080
CMD ["swhurl-v2", "console", "--port", "8080", "--in-cluster"]
# Last, so a new revision does not invalidate the cached layers above.
ARG SOURCE_REVISION=unknown
LABEL org.opencontainers.image.source="https://github.com/samclement/swhurl-platform" \
      org.opencontainers.image.description="swhurl platform web console" \
      org.opencontainers.image.revision="${SOURCE_REVISION}"
ENV SWHURL_SOURCE_REVISION=${SOURCE_REVISION}
