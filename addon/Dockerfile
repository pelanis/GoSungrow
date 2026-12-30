ARG BUILD_FROM=ghcr.io/home-assistant/amd64-base:3.22
FROM ${BUILD_FROM}

ARG BUILD_ARCH=amd64
ARG BUILD_VERSION

SHELL ["/bin/bash", "-euo", "pipefail", "-c"]

RUN case "${BUILD_ARCH}" in \
        aarch64) platform=arm64 ;; \
        amd64) platform=amd64 ;; \
        *) echo "Unsupported architecture: ${BUILD_ARCH}" >&2; exit 1 ;; \
    esac; \
    archive="GoSungrow-linux_${platform}.tar.gz"; \
    release="https://github.com/pelanis/GoSungrow/releases/download/v${BUILD_VERSION}"; \
    cd /tmp; \
    curl -fsSL --retry 3 -O "${release}/${archive}" -O "${release}/checksums.txt"; \
    grep " ${archive}\$" checksums.txt | sha256sum -c -; \
    tar -xzf "${archive}" -C /usr/local/bin GoSungrow; \
    rm "${archive}" checksums.txt

COPY --chmod=755 run.sh /

CMD ["/run.sh"]
